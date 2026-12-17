package main

import (
	"log"
	"os"

	"github.com/EmilMalekovH/Final-Sprint-Task-13/pkg/db"
	"github.com/EmilMalekovH/Final-Sprint-Task-13/pkg/server"
)

const defaultDBFile = "scheduler.db"

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = defaultDBFile
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	port := server.GetPort()

	if err := server.Run(port); err != nil {
		log.Printf("ошибка сервера: %v", err)
	}
}
