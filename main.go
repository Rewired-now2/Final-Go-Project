package main

import (
	"log"
	"os"

	"Final-Project/pkg/db"
	"Final-Project/pkg/server"
)

func main() {
	dbFile := "scheduler.db"

	if env := os.Getenv("TODO_DBFILE"); env != "" {
		dbFile = env
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}

	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
