package app_test

import (
	"bytes"
	"io"
	"os"
	"testing"

	"file-service/internal/adapters/storage"
	"file-service/internal/app"
)

func TestFileService_CRUD(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "test")
	defer func(path string) {
		err := os.RemoveAll(path)
		if err != nil {

		}
	}(tmpDir)

	store := storage.NewLocalStorage(tmpDir)
	svc := app.NewFileService(store)

	content := []byte("hello world")
	fileReader := bytes.NewBuffer(content)

	// Upload
	info, err := svc.Upload(fileReader, "file1.txt")
	if err != nil {
		t.Fatalf("Upload failed: %v", err)
	}
	if info.Name != "file1.txt" {
		t.Fatalf("expected file1.txt, got %s", info.Name)
	}

	// List
	files, err := svc.List()
	if err != nil || len(files) != 1 {
		t.Fatalf("List failed: %v", err)
	}

	// Download
	_, r, err := svc.Download("file1.txt")
	if err != nil {
		t.Fatalf("Download failed: %v", err)
	}
	data, _ := io.ReadAll(r)
	erro := r.Close()
	if erro != nil {
		return
	}
	if string(data) != "hello world" {
		t.Fatalf("Download content mismatch")
	}

	// Rename
	renamed, err := svc.Rename("file1.txt", "file2.txt")
	if err != nil || renamed.NewName != "file2.txt" {
		t.Fatalf("Rename failed: %v", err)
	}

	// Delete
	err = svc.Delete("file2.txt")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}
