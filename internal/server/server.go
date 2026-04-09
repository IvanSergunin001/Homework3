package server

import (
    "log"
    "net/http"
    "time"

    "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type ServerConfig struct {
	Logger log.Logger
	Server http.Server
}

func CreateRouter (w *log.Logger) *http.Server {
	router := http.NewServeMux()
    router.HandleFunc("/upload", handlers.UploadHandler)
    router.HandleFunc("/", handlers.IndexHandler)

	server := &http.Server{
        Addr:           ":8080",
        Handler:        router,
        ErrorLog:       w,
        ReadTimeout:    5 * time.Second,
        WriteTimeout:   10 * time.Second,
        IdleTimeout:    15 * time.Second,
    }

    return server
}