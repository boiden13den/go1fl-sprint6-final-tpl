package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.Logger{}
	server := server.NewServer(&logger)
	err := server.Server.ListenAndServe()
	if err != nil {
		server.Logger.Fatal(err)
	}
}
