package server

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/MrPufix/go_final/pkg/api"
)

func Run() {
	serverPort := os.Getenv("TODO_PORT")
	if serverPort == "" {
		serverPort = "7540"
	}

	api.Init()

	http.Handle("/", http.FileServer(http.Dir("web")))

	log.Printf("Started server on port %s\n", serverPort)
	err := http.ListenAndServe(fmt.Sprintf(":%s", serverPort), nil)
	if err != nil {
		log.Fatal(err)
	}
}
