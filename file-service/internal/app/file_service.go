package app

import (
	"file-service/internal/domain"
	"file-service/internal/ports"
	"io"
)

type FileService struct {
	storage ports.Storage
}

func NewFileService(storage ports.Storage) *FileService {
	return &FileService{storage: storage}
}

func (s *FileService) Upload(file io.Reader, name string) (domain.FileInfo, error) {
	return s.storage.Save(file, name)
}

func (s *FileService) Download(name string) (domain.FileInfo, io.ReadCloser, error) {
	return s.storage.Load(name)
}

func (s *FileService) Delete(name string) error {
	return s.storage.Delete(name)
}

func (s *FileService) List() ([]domain.FileInfo, error) {
	return s.storage.List()
}

func (s *FileService) Rename(oldName string, newName string) (domain.RenameInfo, error) {
	return s.storage.Rename(oldName, newName)
}
