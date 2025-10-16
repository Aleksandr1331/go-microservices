package http_test

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"file-service/internal/app"

	appHttp "file-service/internal/adapters/http"
	"file-service/internal/adapters/storage"
	"github.com/go-chi/chi/v5"
)

// Вспомогательная функция для создания контекста chi
func withChiURLParam(req *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, rctx)
	return req.WithContext(ctx)
}

func TestHandler_UploadAndDownload(t *testing.T) {
	tmpDir := t.TempDir()
	store := storage.NewLocalStorage(tmpDir)
	service := app.NewFileService(store)
	handler := appHttp.NewFileHandler(service)

	// Создаём multipart body
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", "file.txt")
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	part.Write([]byte("test data"))
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/files", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	handler.Upload(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Проверяем, что файл сохранился
	uploadedPath := filepath.Join(tmpDir, "file.txt")
	if _, err := os.Stat(uploadedPath); err != nil {
		t.Fatalf("file not saved: %v", err)
	}

	// Проверяем загрузку
	reqGet := httptest.NewRequest(http.MethodGet, "/files/file.txt", nil)
	reqGet = withChiURLParam(reqGet, "name", "file.txt")
	w2 := httptest.NewRecorder()

	handler.Download(w2, reqGet)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w2.Code)
	}

	data, _ := io.ReadAll(w2.Body)
	if string(data) != "test data" {
		t.Fatalf("expected 'test data', got '%s'", string(data))
	}
}

func TestHandler_Delete(t *testing.T) {
	tmpDir := t.TempDir()
	store := storage.NewLocalStorage(tmpDir)
	service := app.NewFileService(store)
	handler := appHttp.NewFileHandler(service)

	// Создадим тестовый файл
	path := filepath.Join(tmpDir, "delete.txt")
	os.WriteFile(path, []byte("delete me"), 0644)

	req := httptest.NewRequest(http.MethodDelete, "/files/delete.txt", nil)
	req = withChiURLParam(req, "name", "delete.txt")
	w := httptest.NewRecorder()

	handler.Delete(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file still exists after delete")
	}
}

func TestHandler_Rename(t *testing.T) {
	tmpDir := t.TempDir()
	store := storage.NewLocalStorage(tmpDir)
	service := app.NewFileService(store)
	handler := appHttp.NewFileHandler(service)

	// Создаём исходный файл
	oldPath := filepath.Join(tmpDir, "old.txt")
	os.WriteFile(oldPath, []byte("rename me"), 0644)

	// Формируем JSON-тело запроса
	body := bytes.NewBufferString(`{"old_name":"old.txt","new_name":"new.txt"}`)
	req := httptest.NewRequest(http.MethodPut, "/files/rename", body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handler.Rename(w, req)

	// Проверяем статус
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Проверяем, что файл переименован
	if _, err := os.Stat(filepath.Join(tmpDir, "new.txt")); err != nil {
		t.Fatalf("rename failed: %v", err)
	}
}
