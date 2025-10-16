package ports

import (
	"file-service/internal/domain"
	"io"
)

type Storage interface {
	Save(file io.Reader, name string) (domain.FileInfo, error)
	Load(name string) (domain.FileInfo, io.ReadCloser, error)
	Delete(name string) error
	List() ([]domain.FileInfo, error)
	Rename(oldName, newName string) (domain.RenameInfo, error)
}
