package main

import (
	"log"
	"net/http"

	appHttp "file-service/internal/adapters/http"
	"file-service/internal/adapters/storage"
	"file-service/internal/app"

	"github.com/go-chi/chi/v5"

	_ "file-service/docs"
)

func main() {
	store := storage.NewLocalStorage("uploads")
	service := app.NewFileService(store)
	handler := appHttp.NewFileHandler(service)

	r := chi.NewRouter()
	appHttp.RegisterRoutes(r, handler)

	log.Println("Server started on :8080")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
