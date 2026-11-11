package storage

import (
	"fmt"
	"os"
)

type FileStorage struct {
	Path string
}

func (storage *FileStorage) Write(data []byte) error {
	err := os.WriteFile(storage.Path, data, os.ModePerm)
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func (storage *FileStorage) Read() ([]byte, error) {

	data, err := os.ReadFile(storage.Path)
	if err != nil {
		return nil, err
	}

	return data, nil
}
