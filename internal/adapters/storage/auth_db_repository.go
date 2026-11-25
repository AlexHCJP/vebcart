package storage

import (
	"database/sql"
	"fmt"
	"vebinar22/internal/domain"
)

type AuthDbRepository struct {
	db *sql.DB
}

func NewAuthDbRepository(db *sql.DB) *AuthDbRepository {
	return &AuthDbRepository{
		db: db,
	}
}

func (u AuthDbRepository) Auth(email, password string) (string, error) {
	var id *int64
	err := u.db.QueryRow("select id from users where email = $1 and password = $2", email, password).Scan(&id)
	if err != nil {
		return "", err
	}
	fmt.Println(*id)

	token, err := domain.GenerateToken(int(*id))
	if err != nil {
		fmt.Println(err)
		return "", err
	}

	return token, err
}

func (u AuthDbRepository) Create(name, email, password string) error {

	tx, err := u.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var id *int64

	err = tx.QueryRow("insert into users (name, email, password) values ($1, $2, $3) RETURNING id", name, email, password).Scan(&id)
	if err != nil {
		return err
	}

	_, err = tx.Exec("insert into carts (user_id) values ($1)", id)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}
