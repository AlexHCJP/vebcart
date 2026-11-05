package domain

import "errors"

var (
	cartId        int
	cartProductId int
)

type Cart struct {
	Id int `json:"id"`
}

func NewCart() *Cart {
	cartId++
	return &Cart{
		Id: cartId,
	}
}

type CartProduct struct {
	Id        int `json:"id"`
	ProductId int `json:"product_id"`
	CartId    int `json:"cart_id"`
	Count     int `json:"count"`
}

func (cp *CartProduct) ChangeCount(count int) error {
	if count <= 0 {
		return errors.New("Нельзя сделать меньше одного")
	}
	cp.Count = count
	return nil
}

func NewCartProduct(cartId, productId int) *CartProduct {
	cartProductId++
	return &CartProduct{
		Id:        cartProductId,
		ProductId: productId,
		CartId:    cartId,
		Count:     1,
	}
}
