package app

import (
	"vebinar22/internal/ports"
)

type AuthService struct {
	authRepo ports.AuthRepository
}

func NewAuthService(authRepo ports.AuthRepository) *AuthService {
	return &AuthService{
		authRepo: authRepo,
	}
}

func (u *AuthService) Register(name, email, password string) error {
	return u.authRepo.Create(name, email, password)
}

func (u *AuthService) Auth(email, password string) (string, error) {
	return u.authRepo.Auth(email, password)
}
