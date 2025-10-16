package ports

import (
	"file-service/internal/domain"
	"io"
)

type FileService interface {
	Upload(file io.Reader, name string) (domain.FileInfo, error)
	Download(name string) (domain.FileInfo, io.ReadCloser, error)
	Delete(name string) error
	List() ([]domain.FileInfo, error)
	Rename(oldName string, newName string) (domain.RenameInfo, error)
}
