package domain

type User struct {
	Id    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewUser(name string) *User {
	return &User{
		Name: name,
	}
}
