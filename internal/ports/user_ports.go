package ports

import "vebinar22/internal/domain"

type UserRepository interface {
	Create(name, email, password string) (*int64, error)
	GetById(id int) (*domain.User, error)
	GetAll() (*[]domain.User, error)
}

type UserService interface {
	Register(name, email, password string) error
	GetUsers() (*[]domain.User, error)
	Profile(id int) (*domain.User, error)
}
