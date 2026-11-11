package storage

import (
	"errors"
	"vebinar22/internal/domain"
	"vebinar22/pkg/storage"
)

type CartProductRepositoryImpl struct {
	storage storage.JsonFileStorage[[]domain.CartProduct]
}

func NewCartProductRepositoryImpl(storage storage.JsonFileStorage[[]domain.CartProduct]) *CartProductRepositoryImpl {
	return &CartProductRepositoryImpl{
		storage: storage,
	}
}

func (c CartProductRepositoryImpl) Get(cartProductId int) (*domain.CartProduct, error) {
	cartProducts, err := c.storage.Read()
	if err != nil {
		return nil, err
	}

	for _, cp := range *cartProducts {
		if cp.Id == cartProductId {
			return &cp, nil
		}
	}
	return nil, errors.New("Not found")
}

func (c CartProductRepositoryImpl) GetByCartId(cartId int) ([]domain.CartProduct, error) {
	cartProducts, err := c.GetAll()
	if err != nil {
		return nil, err
	}

	newCartProducts := []domain.CartProduct{}

	for _, cp := range cartProducts {
		if cp.CartId == cartId {
			newCartProducts = append(newCartProducts, cp)
		}
	}
	return newCartProducts, nil
}

func (c CartProductRepositoryImpl) GetAll() ([]domain.CartProduct, error) {
	cartProducts, err := c.storage.Read()
	if err != nil {
		return nil, err
	}

	return *cartProducts, nil
}

func (c CartProductRepositoryImpl) Create(cartProduct *domain.CartProduct) error {
	cartProducts, err := c.GetAll()
	if err != nil {
		return err
	}

	cartProducts = append(cartProducts, *cartProduct)

	err = c.storage.Write(cartProducts)
	if err != nil {
		return err
	}

	return nil
}

func (c CartProductRepositoryImpl) Set(cartProductId, count int) error {
	cartProduct, err := c.Get(cartProductId)
	if err != nil {
		return err
	}

	if err = cartProduct.ChangeCount(count); err != nil {
		return err
	}

	cartProducts, err := c.GetAll()
	if err != nil {
		return err
	}

	var newCartProducts []domain.CartProduct

	for _, cp := range cartProducts {
		if cp.Id == cartProduct.Id {
			newCartProducts = append(newCartProducts, *cartProduct)
			continue
		}
		newCartProducts = append(newCartProducts, cp)
	}

	err = c.storage.Write(newCartProducts)
	if err != nil {
		return err
	}

	return nil
}

func (c CartProductRepositoryImpl) Delete(cartProductId int) error {
	cartProduct, err := c.Get(cartProductId)
	if err != nil {
		return err
	}
	cartProducts, err := c.GetAll()
	if err != nil {
		return err
	}

	var newCartProducts []domain.CartProduct
	for _, cp := range cartProducts {

		if cp.Id == cartProduct.Id {
			continue
		}
		newCartProducts = append(newCartProducts, cp)
	}

	if err = c.storage.Write(newCartProducts); err != nil {
		return err
	}

	return nil
}
