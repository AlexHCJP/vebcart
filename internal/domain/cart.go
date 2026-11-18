package domain

import "errors"

type Cart struct {
	Id int `json:"id"`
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
	return &CartProduct{
		ProductId: productId,
		CartId:    cartId,
		Count:     1,
	}
}
