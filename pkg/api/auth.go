package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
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

// passwordHash возвращает SHA-256 хэш пароля.
func passwordHash(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

// signingKey формирует ключ подписи JWT на основе текущего пароля.
func signingKey(password string) []byte {
	sum := sha256.Sum256([]byte("todo-scheduler:" + password))
	return sum[:]
}

// createToken создаёт JWT-токен со сроком действия восемь часов.
func createToken(password string) (string, error) {
	now := time.Now()

	claims := authClaims{
		PasswordHash: passwordHash(password),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(8 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(signingKey(password))
}

// validateToken проверяет подпись JWT, срок действия
// и соответствие токена текущему паролю.
func validateToken(tokenString, password string) bool {
	if tokenString == "" {
		return false
	}

	claims := new(authClaims)

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, fmt.Errorf("неподдерживаемый алгоритм подписи")
			}

			return signingKey(password), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid {
		return false
	}

	expectedHash := passwordHash(password)

	return subtle.ConstantTimeCompare(
		[]byte(claims.PasswordHash),
		[]byte(expectedHash),
	) == 1
}

// signInHandler проверяет пароль и возвращает JWT-токен.
func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{
			"error": "метод не поддерживается",
		})
		return
	}

	var request signInRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	password := os.Getenv("TODO_PASSWORD")

	if request.Password != password {
		writeJSON(w, map[string]string{
			"error": "неверный пароль",
		})
		return
	}

	token, err := createToken(password)
	if err != nil {
		writeJSON(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, map[string]string{
		"token": token,
	})
}

// auth проверяет JWT-токен для защищённых API-запросов.
// Если TODO_PASSWORD не задан, аутентификация отключена.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		password := os.Getenv("TODO_PASSWORD")

		if password == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || !validateToken(cookie.Value, password) {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
