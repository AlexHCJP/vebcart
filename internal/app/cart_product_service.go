package app

import (
	"log/slog"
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
	cartProducts, err := c.cpRepo.GetByCartId(cartId)
	if err != nil {
		slog.Error("GetByCartId", err)
	}
	return cartProducts, err
}

func (c CartProductServiceImpl) Add(cartId, productId int) error {
	cp, err := c.cpRepo.GetProductInCartByID(cartId, productId)
	if cp != nil {
		err = c.ChangeCount(cp.Id, cp.Count+1)
		if err != nil {
			slog.Error("Change Count", err)
		}
		return err
	}

	cp = domain.NewCartProduct(cartId, productId)

	err = c.cpRepo.Create(cp)
	if err != nil {
		slog.Error("Create", err)
	}
	return err
}

func (c CartProductServiceImpl) Delete(cartProductId int) error {
	err := c.cpRepo.Delete(cartProductId)
	if err != nil {
		slog.Error("Delete", "err", err)
	}
	return err
}

func (c CartProductServiceImpl) ChangeCount(cartProductId, count int) error {
	if _, err := c.cpRepo.Get(cartProductId); err != nil {
		slog.Error("Get", err)
		return err
	}

	if err := c.cpRepo.Set(cartProductId, count); err != nil {
		slog.Error("Set", err)
	}
	return nil
}
