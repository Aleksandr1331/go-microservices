package storage

import (
	"file-service/internal/domain"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) *LocalStorage {
	os.MkdirAll(root, os.ModePerm)
	return &LocalStorage{root: root}
}

func (s *LocalStorage) Save(file io.Reader, name string) (domain.FileInfo, error) {
	path := filepath.Join(s.root, name)
	dst, err := os.Create(path)
	if err != nil {
		return domain.FileInfo{}, err
	}
	defer dst.Close()

	size, err := io.Copy(dst, file)
	if err != nil {
		return domain.FileInfo{}, err
	}

	info := domain.FileInfo{
		Name: name,
		Size: size,
		Path: path,
	}
	return info, nil
}

func (s *LocalStorage) Load(name string) (domain.FileInfo, io.ReadCloser, error) {
	path := filepath.Join(s.root, name)
	file, err := os.Open(path)
	if err != nil {
		return domain.FileInfo{}, nil, err
	}
	info, _ := file.Stat()
	return domain.FileInfo{Name: name, Path: path, Size: info.Size()}, file, nil
}

func (s *LocalStorage) Delete(name string) error {
	path := filepath.Join(s.root, name)
	return os.Remove(path)
}

func (s *LocalStorage) List() ([]domain.FileInfo, error) {
	files, err := os.ReadDir(s.root)
	if err != nil {
		return nil, err
	}

	var list []domain.FileInfo
	for _, f := range files {
		if info, err := f.Info(); err == nil {
			list = append(list, domain.FileInfo{
				Name: f.Name(),
				Path: filepath.Join(s.root, f.Name()),
				Size: info.Size(),
			})
		}
	}
	return list, nil
}

func (s *LocalStorage) Rename(oldName, newName string) (domain.RenameInfo, error) {
	oldPath := filepath.Join(s.root, oldName)
	newPath := filepath.Join(s.root, newName)

	if _, err := os.Stat(oldPath); os.IsNotExist(err) {
		return domain.RenameInfo{}, fmt.Errorf("file %s does not exist", oldName)
	}

	err := os.Rename(oldPath, newPath)
	if err != nil {
		return domain.RenameInfo{}, err
	}

	info := domain.RenameInfo{
		OldName: oldName,
		NewName: newName,
		Path:    newPath,
	}
	return info, nil
}
