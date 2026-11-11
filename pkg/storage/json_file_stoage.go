package storage

import (
	"encoding/json"
	"fmt"
	"os"
)

type JsonFileStorage[T any] struct {
	Path string
}

func (storage *JsonFileStorage[T]) Write(data T) error {
	bytes, err := json.Marshal(data)

	if err = os.WriteFile(storage.Path, bytes, os.ModePerm); err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func (storage *JsonFileStorage[T]) Read() (*T, error) {
	bytes, err := os.ReadFile(storage.Path)
	if err != nil {
		return nil, err
	}

	var data *T
	if err = json.Unmarshal(bytes, &data); err != nil {
		return nil, err
	}

	return data, nil
}
