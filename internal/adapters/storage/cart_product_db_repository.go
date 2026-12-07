package storage

import (
	"database/sql"
	"vebinar22/internal/domain"
	"vebinar22/pkg/pagination"
)

type CartProductDBRepositoryImpl struct {
	db *sql.DB
}

func (c CartProductDBRepositoryImpl) GetProductInCartByID(cartId int, productId int) (*domain.CartProduct, error) {
	cartProduct := domain.CartProduct{}
	if err := c.db.QueryRow("select id, product_id, cart_id, count from cart_products where cart_id = $1 AND product_id = $2", cartId, productId).Scan(&cartProduct.Id, &cartProduct.ProductId, &cartProduct.CartId, &cartProduct.Count); err != nil {
		return nil, err
	}
	return &cartProduct, nil
}

func (c CartProductDBRepositoryImpl) Get(cartProductId int) (*domain.CartProduct, error) {

	cartProduct := domain.CartProduct{}
	if err := c.db.QueryRow("select id, product_id, cart_id, count from cart_products where id = $1", cartProductId).Scan(&cartProduct.Id, &cartProduct.ProductId, &cartProduct.CartId, &cartProduct.Count); err != nil {
		return nil, err
	}
	return &cartProduct, nil
}

func (c CartProductDBRepositoryImpl) GetAll() ([]domain.CartProduct, error) {

	rows, err := c.db.Query("select id, product_id, cart_id, count from cart_products")
	if err != nil {
		return nil, err
	}

	cartProducts := []domain.CartProduct{}
	for rows.Next() {
		cartProduct := domain.CartProduct{}

		if err = rows.Scan(&cartProduct.Id, &cartProduct.ProductId, &cartProduct.CartId, &cartProduct.Count); err != nil {
			return nil, err
		}

		cartProducts = append(cartProducts, cartProduct)
	}
	return cartProducts, nil
}

func (c CartProductDBRepositoryImpl) GetByCartId(cartId int, pp *pagination.OffsetPageParams) ([]domain.CartProduct, error) {
	rows, err := c.db.Query("select id, product_id, cart_id, count from cart_products where cart_id = $1 limit $2 offset $3", cartId, pp.Limit, pp.Offset)
	if err != nil {
		return nil, err
	}

	cartProducts := make([]domain.CartProduct, 0, pp.Limit)
	for rows.Next() {
		cartProduct := domain.CartProduct{}

		if err = rows.Scan(&cartProduct.Id, &cartProduct.ProductId, &cartProduct.CartId, &cartProduct.Count); err != nil {
			return nil, err
		}

		cartProducts = append(cartProducts, cartProduct)
	}
	return cartProducts, nil
}

func (c CartProductDBRepositoryImpl) Create(cartProduct *domain.CartProduct) error {
	_, err := c.db.Exec("insert into cart_products (product_id, cart_id) values ($1, $2)", cartProduct.ProductId, cartProduct.CartId)
	return err
}

func (c CartProductDBRepositoryImpl) Set(cartProductId, count int) error {
	_, err := c.db.Exec("update cart_products set count = $1 where id = $2", count, cartProductId)
	return err
}

func (c CartProductDBRepositoryImpl) Delete(cartProductId int) error {
	_, err := c.db.Exec("delete from cart_products where id = $1", cartProductId)
	return err
}

func NewCartProductDBRepositoryImpl(db *sql.DB) *CartProductDBRepositoryImpl {
	return &CartProductDBRepositoryImpl{
		db: db,
	}
}

// Внешний порт(Http) -> service -> repository -> Внутренний порт(Postgress, JSON FILE)
