package storage

type Storage[T any] interface {
	Write(data T) error
	Read() (T, error)
}
