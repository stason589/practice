package service

import "os"

type FilePresenter struct {
	path string
}

func NewFilePresenter(path string) *FilePresenter {
	if path == "" {
		path = "default.txt"
	}
	return &FilePresenter{path: path}
}

func (fp *FilePresenter) present(data []string) error {
	file, err := os.Create(fp.path)
	if err != nil {
		return err
	}
	defer file.Close()
	for _, line := range data {
		_, err = file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}
	return nil
}
