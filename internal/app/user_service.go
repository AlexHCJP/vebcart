package app

import (
	"vebinar22/internal/domain"
	"vebinar22/internal/ports"
)

type UserService struct {
	cartRepo ports.CartRepository
	userRepo ports.UserRepository
}

func NewUserService(cartRepo ports.CartRepository, userRepo ports.UserRepository) *UserService {
	return &UserService{
		cartRepo: cartRepo,
		userRepo: userRepo,
	}
}

func (u UserService) Register(name, email, password string) error {
	id, err := u.userRepo.Create(name, email, password)
	if err != nil {
		return err
	}
	err = u.cartRepo.Create(int(*id))
	return err
}

func (u UserService) GetUsers() (*[]domain.User, error) {
	all, err := u.userRepo.GetAll()
	return all, err
}

func (u UserService) Profile(id int) (*domain.User, error) {
	user, err := u.userRepo.GetById(id)
	return user, err
}
