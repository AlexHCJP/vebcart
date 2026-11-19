package storage

import (
	"database/sql"
	"vebinar22/internal/domain"
)

type UserDbRepository struct {
	db *sql.DB
}

func NewUserDbRepository(db *sql.DB) *UserDbRepository {
	return &UserDbRepository{
		db: db,
	}
}

func (u UserDbRepository) Create(name, email, password string) (*int64, error) {
	var id *int64

	u.db.QueryRow("insert into users (name, email, password) values ($1, $2, $3) RETURNING id", name, email, password).Scan(&id)

	return id, nil
}

func (u UserDbRepository) GetById(id int) (*domain.User, error) {
	var user domain.User
	if err := u.db.QueryRow("select id, name, email from users where id = $1", id).Scan(&user.Id, &user.Name, &user.Email); err != nil {
		return nil, err
	}
	return &user, nil
}

func (u UserDbRepository) GetAll() (*[]domain.User, error) {
	users := []domain.User{}
	rows, err := u.db.Query("select id, name, email from users")
	if err != nil {
		return nil, err
	}

	if rows.Next() {
		var user domain.User
		err = rows.Scan(&user.Id, &user.Name, &user.Email)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return &users, nil
}
