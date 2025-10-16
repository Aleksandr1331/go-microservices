package domain

type FileInfo struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type RenameInfo struct {
	OldName string `json:"oldName"`
	NewName string `json:"newName"`
	Path    string `json:"path"`
}
