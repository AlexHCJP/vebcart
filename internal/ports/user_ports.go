package ports

import "vebinar22/internal/domain"

type UserRepository interface {
	GetById(id int) (*domain.User, error)
	GetAll() (*[]domain.User, error)
}

type UserService interface {
	GetUsers() (*[]domain.User, error)
	Profile(id int) (*domain.User, error)
}
