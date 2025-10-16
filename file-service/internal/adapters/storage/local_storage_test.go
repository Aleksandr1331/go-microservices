package storage_test

import (
	"bytes"
	"io"
	"os"
	"testing"

	"file-service/internal/adapters/storage"
)

func setupTempStorage(t *testing.T) (*storage.LocalStorage, func()) {
	dir := t.TempDir()
	store := storage.NewLocalStorage(dir)
	return store, func() { os.RemoveAll(dir) }
}

func TestLocalStorage_SaveAndLoad(t *testing.T) {
	store, cleanup := setupTempStorage(t)
	defer cleanup()

	content := []byte("hello world")
	info, err := store.Save(bytes.NewBuffer(content), "test.txt")
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if info.Name != "test.txt" || info.Size != int64(len(content)) {
		t.Errorf("Save returned wrong info: %+v", info)
	}

	loadedInfo, reader, err := store.Load("test.txt")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	defer reader.Close()

	if loadedInfo.Name != "test.txt" || loadedInfo.Size != int64(len(content)) {
		t.Errorf("Load returned wrong info: %+v", loadedInfo)
	}

	data, _ := io.ReadAll(reader)
	if string(data) != string(content) {
		t.Errorf("Load returned wrong content: %s", string(data))
	}
}

func TestLocalStorage_Delete(t *testing.T) {
	store, cleanup := setupTempStorage(t)
	defer cleanup()

	store.Save(bytes.NewBuffer([]byte("x")), "del.txt")
	err := store.Delete("del.txt")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, _, err = store.Load("del.txt")
	if err == nil {
		t.Errorf("Expected error when loading deleted file")
	}
}

func TestLocalStorage_List(t *testing.T) {
	store, cleanup := setupTempStorage(t)
	defer cleanup()

	store.Save(bytes.NewBuffer([]byte("a")), "f1.txt")
	store.Save(bytes.NewBuffer([]byte("b")), "f2.txt")

	list, err := store.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("Expected 2 files, got %d", len(list))
	}

	names := map[string]bool{}
	for _, f := range list {
		names[f.Name] = true
	}
	if !names["f1.txt"] || !names["f2.txt"] {
		t.Errorf("List missing files: %+v", list)
	}
}

func TestLocalStorage_Rename(t *testing.T) {
	store, cleanup := setupTempStorage(t)
	defer cleanup()

	store.Save(bytes.NewBuffer([]byte("content")), "old.txt")

	info, err := store.Rename("old.txt", "new.txt")
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}
	if info.OldName != "old.txt" || info.NewName != "new.txt" {
		t.Errorf("Rename returned wrong info: %+v", info)
	}

	_, _, err = store.Load("old.txt")
	if err == nil {
		t.Errorf("Old file still exists after rename")
	}

	loaded, reader, err := store.Load("new.txt")
	if err != nil {
		t.Fatalf("Load after rename failed: %v", err)
	}
	reader.Close()
	if loaded.Name != "new.txt" {
		t.Errorf("Loaded file has wrong name: %s", loaded.Name)
	}
}

func TestLocalStorage_RenameNotExist(t *testing.T) {
	store, cleanup := setupTempStorage(t)
	defer cleanup()

	_, err := store.Rename("nofile.txt", "new.txt")
	if err == nil {
		t.Errorf("Expected error when renaming non-existent file")
	}
}
