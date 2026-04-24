package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server оборачивает http.Server и добавляет логгер
type Server struct {
	Logger *log.Logger
	Server *http.Server
}

// NewServer создаёт новый HTTP-сервер с заданным логгером
func NewServer(logger *log.Logger) *Server {
	// Регистрируем обработчики глобально
	http.HandleFunc("/", handlers.GetPage)
	http.HandleFunc("/upload", handlers.UploadFile)

	srv := &Server{
		Logger: logger,
		Server: &http.Server{
			Addr:         ":8080",
			Handler:      nil,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
	return srv
}
