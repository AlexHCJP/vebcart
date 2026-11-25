package ports

type AuthRepository interface {
	Create(name, email, password string) error
	Auth(email, password string) (string, error)
}

type AuthService interface {
	Register(name, email, password string) error
	Auth(email, password string) (string, error)
}
