package app

import (
	"vebinar22/internal/domain"
	"vebinar22/internal/ports"
)

type CartProductServiceImpl struct {
	cpRepo ports.CartProductRepository
}

func NewCartProductServiceImpl(cpRepo ports.CartProductRepository) *CartProductServiceImpl {
	return &CartProductServiceImpl{
		cpRepo: cpRepo,
	}
}

func (c CartProductServiceImpl) GetAll(cartId int) ([]domain.CartProduct, error) {
	return c.cpRepo.GetAll(cartId)
}

func (c CartProductServiceImpl) Add(cartId, productId int) error {
	cp := domain.NewCartProduct(cartId, productId)

	err := c.cpRepo.Create(cp)
	return err
}

func (c CartProductServiceImpl) Delete(cartProductId int) error {
	err := c.cpRepo.Delete(cartProductId)
	return err
}

func (c CartProductServiceImpl) ChangeCount(cartProductId, count int) error {
	err := c.cpRepo.Set(cartProductId, count)
	return err
}
