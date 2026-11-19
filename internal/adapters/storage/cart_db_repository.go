package storage

import "database/sql"

type CartDbRepository struct {
	db *sql.DB
}

func (u CartDbRepository) Create(userId int) error {
	_, err := u.db.Exec("insert into carts (user_id) values ($1)", userId)
	return err
}

func NewCartDbRepository(db *sql.DB) *CartDbRepository {
	return &CartDbRepository{
		db: db,
	}
}
