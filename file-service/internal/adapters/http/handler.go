package http

import (
	"encoding/json"
	"file-service/internal/ports"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type FileHandler struct {
	service ports.FileService
}

func NewFileHandler(service ports.FileService) *FileHandler {
	return &FileHandler{service: service}
}

// Upload godoc
// @Summary Загружает файл
// @Description Принимает multipart/form-data и сохраняет файл
// @Tags files
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Файл для загрузки"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /files [post]
func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	info, err := h.service.Upload(file, header.Filename)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	WriteJSON(w, http.StatusOK, info)
}

// List godoc
// @Summary Получает список всех файлов
// @Description Возвращает массив информации о файлах
// @Tags files
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Failure 500 {string} string
// @Router /files [get]
func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	files, err := h.service.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, http.StatusOK, files)
}

// Download godoc
// @Summary Скачивает файл
// @Description Возвращает файл по имени
// @Tags files
// @Produce application/octet-stream
// @Param name path string true "Имя файла"
// @Success 200 {file} file
// @Failure 404 {string} string
// @Failure 500 {string} string
// @Router /files/{name} [get]
func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")

	info, file, err := h.service.Download(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Disposition", "attachment; filename="+info.Name)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)

	_, copyErr := io.Copy(w, file)
	if copyErr != nil {
		http.Error(w, copyErr.Error(), http.StatusInternalServerError)
	}
}

// Delete godoc
// @Summary Удаляет файл
// @Description Удаляет файл по имени
// @Tags files
// @Param name path string true "Имя файла"
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 500 {string} string
// @Router /files/{name} [delete]
func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")

	err := h.service.Delete(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{
		"message": "file deleted successfully",
	})
}

// Rename godoc
// @Summary Переименовывает файл
// @Description Меняет имя файла на новое
// @Tags files
// @Accept json
// @Produce json
// @Param old_name body string true "Текущее имя файла"
// @Param new_name body string true "Новое имя файла"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /files/rename [put]
func (h *FileHandler) Rename(w http.ResponseWriter, r *http.Request) {
	var body struct {
		OldName string `json:"old_name"`
		NewName string `json:"new_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	info, err := h.service.Rename(body.OldName, body.NewName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	WriteJSON(w, http.StatusOK, info)
}
