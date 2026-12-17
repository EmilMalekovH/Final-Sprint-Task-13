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

// GetPort возвращает порт сервера из переменной окружения
// или порт по умолчанию.
func GetPort() string {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		return defaultPort
	}

	return port
}

// Run регистрирует обработчики и запускает HTTP-сервер.
func Run(port string) error {
	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("Сервер запущен на порту %s", port)

	return http.ListenAndServe(":"+port, nil)
}
