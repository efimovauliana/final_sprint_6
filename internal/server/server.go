package server

import (
    "log"
    "net/http"
    "time"

    "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
    logger *log.Logger
    server *http.Server
}

func NewServer(logger *log.Logger) *Server {

    router := http.NewServeMux()

    router.HandleFunc("/", handlers.IndexHandler)

    router.HandleFunc("/upload", handlers.UploadHandler(logger))
    
    httpServer := &http.Server{
        Addr:         ":8080",
        Handler:      router,
        ErrorLog:     logger,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  15 * time.Second,
    }
    
    // Возвращаем указатель на Server
    return &Server{
        logger: logger,
        server: httpServer,
    }
}

// Start запускает сервер
func (s *Server) Start() error {
    s.logger.Printf("Starting server on :8080")
    return s.server.ListenAndServe()
}

// Stop останавливает сервер
func (s *Server) Stop() error {
    return s.server.Close()
}