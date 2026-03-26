package main

import (
	"log"
	"os"

	"github.com/MrPufix/go_final/pkg/db"
	"github.com/MrPufix/go_final/pkg/server"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init(dbFile)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	server.Run()
}
