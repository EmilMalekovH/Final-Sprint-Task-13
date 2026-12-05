package server

import (
	"log"
	"net/http"
	"os"

	"github.com/EmilMalekovH/Final-Sprint-Task-13/pkg/api"
)

const (
	defaultPort = "7540"
	webDir      = "./web"
)

// GetPort возвращает порт из переменной окружения TODO_PORT.
// Если переменная не задана, используется порт по умолчанию.
func GetPort() string {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		return defaultPort
	}

	return port
}

// Run регистрирует обработчики и запускает HTTP-сервер.
func Run(port string) {
	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("Сервер запущен на порту %s", port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
