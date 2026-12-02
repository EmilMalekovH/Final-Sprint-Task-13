package server

import (
	"log"
	"net/http"
	"os"
)

const (
	defaultPort = "7540"
	webDir      = "./web"
)

func GetPort() string {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		return defaultPort
	}

	return port
}

func Run(port string) {
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("Сервер запущен на порту %s", port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
