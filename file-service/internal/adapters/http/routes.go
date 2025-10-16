package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

func RegisterRoutes(r *chi.Mux, h *FileHandler) {
	r.Get("/files", h.List)
	r.Post("/files", h.Upload)
	r.Get("/files/{name}", h.Download)
	r.Delete("/files/{name}", h.Delete)
	r.Put("/files/rename", h.Rename)

	r.Get("/swagger/*", httpSwagger.WrapHandler)
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
