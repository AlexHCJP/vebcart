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
	all, err := c.cpRepo.GetByCartId(cartId)
	if err != nil {
		slog.Error("GetByCartId", err)
		return err
	}

	for _, product := range all {
		if product.ProductId == productId && product.CartId == cartId {
			err = c.cpRepo.Set(product.Id, product.Count+1)
			if err != nil {
				slog.Error("Set", err)
				return err
			}
			return nil
		}
	}

	cp := domain.NewCartProduct(cartId, productId)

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
	err := c.cpRepo.Set(cartProductId, count)
	if err != nil {
		slog.Error("Set", err)
	}
	return err
}
