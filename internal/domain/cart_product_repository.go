package domain

import (
	"errors"
	"fmt"
	"vebinar22/internal/adapters/storage"
)

type CartProductRepositoryImpl struct {
	storage storage.JsonFileStorage[[]CartProduct]
}

func NewCartProductRepositoryImpl(storage storage.JsonFileStorage[[]CartProduct]) *CartProductRepositoryImpl {
	return &CartProductRepositoryImpl{
		storage: storage,
	}
}

func (c CartProductRepositoryImpl) Get(cartProductId int) (*CartProduct, error) {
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

func (c CartProductRepositoryImpl) GetAll(cartId int) ([]CartProduct, error) {
	cartProducts, err := c.storage.Read()
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	fmt.Println(cartProducts)
	newCartProducts := []CartProduct{}

	for _, cp := range *cartProducts {
		if cp.CartId == cartId {
			newCartProducts = append(newCartProducts, cp)
		}

	}

	return newCartProducts, nil
}

func (c CartProductRepositoryImpl) Create(cartProduct *CartProduct) error {
	cartProducts, err := c.GetAll(cartProduct.CartId)
	if err != nil {
		return err
	}

	var newCartProducts []CartProduct

	for _, cp := range cartProducts {
		if cp.Id == cartProduct.Id {
			newCartProducts = append(newCartProducts, *cartProduct)
		}
		newCartProducts = append(newCartProducts, cp)
	}

	err = c.storage.Write(newCartProducts)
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

	cartProducts, err := c.GetAll(cartProduct.CartId)
	if err != nil {
		return err
	}

	var newCartProducts []CartProduct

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
	cartProducts, err := c.GetAll(cartProduct.CartId)
	if err != nil {
		return err
	}

	var newCartProducts []CartProduct
	for _, cp := range cartProducts {
		if cp.Id == cartProduct.Id {
			break
		}
		newCartProducts = append(newCartProducts, cp)
	}

	if err = c.storage.Write(newCartProducts); err != nil {
		return err
	}

	return nil
}
