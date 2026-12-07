package ports

import (
	"vebinar22/internal/domain"
	"vebinar22/pkg/pagination"
)

// Внешний порт
type CartProductRepository interface {
	Get(cartProductId int) (*domain.CartProduct, error)
	GetAll() ([]domain.CartProduct, error)
	GetByCartId(cartId int, params *pagination.OffsetPageParams) ([]domain.CartProduct, error)
	Create(cartProduct *domain.CartProduct) error
	Set(cartProductId, count int) error
	Delete(cartProductId int) error
	GetProductInCartByID(cartId int, productId int) (*domain.CartProduct, error)
}

// Внутренний порт
type CartProductService interface {
	Add(cartId, productId int) error
	Delete(cartProductId int) error
	ChangeCount(cartProductId, count int) error
	GetAll(cartId int, params *pagination.OffsetPageParams) ([]domain.CartProduct, error)
}

// DI - Dependency Injection
// Solid - (d) -> Dependency Inversion
