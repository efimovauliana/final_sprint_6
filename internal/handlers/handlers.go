package handlers

import (
    "io"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "time"
	"strings"

    "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        // Если метод не GET - возвращаем ошибку
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }
    http.ServeFile(w, r, "index.html")
}

func UploadHandler(logger *log.Logger) http.HandlerFunc {
    // Возвращаем функцию, которая будет обрабатывать запросы
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        err := r.ParseMultipartForm(10 << 20)
        if err != nil {
            logger.Printf("Error parsing form: %v", err)
            http.Error(w, "Error parsing form", http.StatusInternalServerError)
            return
        }
        
		file, handler, err := r.FormFile("myFile")  
        if err != nil {
            logger.Printf("Error getting file from form: %v", err)
            http.Error(w, "Error getting file", http.StatusInternalServerError)
            return
        }
        defer file.Close()
        
        logger.Printf("Uploaded file: %s, size: %d bytes", handler.Filename, handler.Size)
        
        content, err := io.ReadAll(file)
        if err != nil {
            logger.Printf("Error reading file: %v", err)
            http.Error(w, "Error reading file", http.StatusInternalServerError)
            return
        }
        
        // Функция автоопределения из пакета service
        converted, err := service.AutoDetectAndConvert(string(content))
        if err != nil {
            logger.Printf("Error converting content: %v", err)
            http.Error(w, "Error converting content", http.StatusInternalServerError)
            return
        }
        
        timestamp := time.Now().UTC().Format("02.01.2006 15:04:05")
		safeTimestamp := strings.ReplaceAll(timestamp, ":", "-")

        ext := filepath.Ext(handler.Filename)
        if ext == "" {
            ext = ".txt"
        }
        newFilename := "converted_" + safeTimestamp + ext
        
        err = os.WriteFile(newFilename, []byte(converted), 0755)
        if err != nil {
            logger.Printf("Error writing file: %v", err)
            http.Error(w, "Error writing file", http.StatusInternalServerError)
            return
        }
        
        logger.Printf("Saved converted file: %s", newFilename)
        
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(converted))
    }
}