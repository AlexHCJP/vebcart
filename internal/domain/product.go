package domain

type Product struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

var (
	productId int
)

func NewProduct() *Product {
	productId++
	return &Product{
		Id: productId,
	}
}
