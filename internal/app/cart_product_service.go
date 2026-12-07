package app

import (
	"log/slog"
	"vebinar22/internal/domain"
	"vebinar22/internal/ports"
	"vebinar22/pkg/pagination"
)

type CartProductServiceImpl struct {
	cpRepo func() ports.CartProductRepository
}

func NewCartProductServiceImpl(cpRepo func() ports.CartProductRepository) *CartProductServiceImpl {
	return &CartProductServiceImpl{
		cpRepo: cpRepo,
	}
}

func (c CartProductServiceImpl) GetAll(cartId int, params *pagination.OffsetPageParams) ([]domain.CartProduct, error) {
	cartProducts, err := c.cpRepo().GetByCartId(cartId, params)
	if err != nil {
		slog.Error("GetByCartId", err)
	}
	return cartProducts, err
}

func (c CartProductServiceImpl) Add(cartId, productId int) error {
	repo := c.cpRepo()

	cp, err := repo.GetProductInCartByID(cartId, productId)
	if cp != nil {
		err = c.ChangeCount(cp.Id, cp.Count+1)
		if err != nil {
			slog.Error("Change Count", err)
		}
		return err
	}

	cp = domain.NewCartProduct(cartId, productId)

	err = repo.Create(cp)
	if err != nil {
		slog.Error("Create", err)
	}
	return err
}

func (c CartProductServiceImpl) Delete(cartProductId int) error {
	err := c.cpRepo().Delete(cartProductId)
	if err != nil {
		slog.Error("Delete", "err", err)
	}
	return err
}

func (c CartProductServiceImpl) ChangeCount(cartProductId, count int) error {
	repo := c.cpRepo()
	if _, err := repo.Get(cartProductId); err != nil {
		slog.Error("Get", err)
		return err
	}

	if err := repo.Set(cartProductId, count); err != nil {
		slog.Error("Set", err)
	}
	return nil
}
