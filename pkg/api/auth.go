package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type signInRequest struct {
	Password string `json:"password"`
}

type authClaims struct {
	PasswordHash string `json:"password_hash"`
	jwt.RegisteredClaims
}

var password string

// loadAuthConfig считывает пароль из переменной окружения один раз при запуске.
func loadAuthConfig() {
	password = os.Getenv("TODO_PASSWORD")
}

// passwordHash возвращает SHA-256 хэш пароля.
func passwordHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// signingKey формирует ключ подписи JWT на основе текущего пароля.
func signingKey(value string) []byte {
	sum := sha256.Sum256([]byte("todo-scheduler:" + value))
	return sum[:]
}

// createToken создаёт JWT-токен без ограничения срока действия.
func createToken(value string) (string, error) {
	claims := authClaims{
		PasswordHash: passwordHash(value),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(signingKey(value))
}

// validateToken проверяет подпись JWT
// и соответствие токена текущему паролю.
func validateToken(tokenString, value string) bool {
	if tokenString == "" {
		return false
	}

	claims := new(authClaims)

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return signingKey(value), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid {
		return false
	}

	expectedHash := passwordHash(value)

	return subtle.ConstantTimeCompare(
		[]byte(claims.PasswordHash),
		[]byte(expectedHash),
	) == 1
}

// signInHandler проверяет пароль и возвращает JWT-токен.
func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "метод не поддерживается",
		})
		return
	}

	var request signInRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if request.Password != password {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "неверный пароль",
		})
		return
	}

	token, err := createToken(password)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"token": token,
	})
}

// auth проверяет JWT-токен для защищённых API-запросов.
// Если TODO_PASSWORD не задан, аутентификация отключена.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if password == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || !validateToken(cookie.Value, password) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Authentication required",
			})
			return
		}

		next(w, r)
	}
}
