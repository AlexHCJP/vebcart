package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"vebinar22/internal/ports"
)

type CartProductHandlers struct {
	cartProductSvc ports.CartProductService
}

func NewCartProductHandlers(cartProductSvc ports.CartProductService) *CartProductHandlers {
	return &CartProductHandlers{
		cartProductSvc: cartProductSvc,
	}
}

func (api *CartProductHandlers) Register(mux *http.ServeMux) {
	mux.Handle("POST /cart/product", logMiddleware(http.HandlerFunc(api.CreateProduct)))
	mux.Handle("DELETE /cart/product", logMiddleware(http.HandlerFunc(api.DeleteProduct)))
	mux.Handle("PATCH /cart/product", logMiddleware(http.HandlerFunc(api.ChangeCountProduct)))
	mux.Handle("GET /cart/{id}/product", logMiddleware(http.HandlerFunc(api.GetProductFromCart)))
}

type createProductData struct {
	CartId    int `json:"cart_id"`
	ProductId int `json:"product_id"`
}

type deleteProductFromCartData struct {
	CartProductId int `json:"cart_product_id"`
}

type changeCountProductInCartData struct {
	CartProductId int `json:"cart_product_id"`
	Count         int `json:"count"`
}

func (api *CartProductHandlers) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var cpd *createProductData
	if err := json.NewDecoder(r.Body).Decode(&cpd); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}

	if err := api.cartProductSvc.Add(cpd.CartId, cpd.ProductId); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	return
}

func (api *CartProductHandlers) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	var cpd *deleteProductFromCartData
	if err := json.NewDecoder(r.Body).Decode(&cpd); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}

	if err := api.cartProductSvc.Delete(cpd.CartProductId); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	return
}

func (api *CartProductHandlers) ChangeCountProduct(w http.ResponseWriter, r *http.Request) {
	var cpd *changeCountProductInCartData
	if err := json.NewDecoder(r.Body).Decode(&cpd); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}

	if err := api.cartProductSvc.ChangeCount(cpd.CartProductId, cpd.Count); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	return
}

func (api *CartProductHandlers) GetProductFromCart(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.PathValue("id"))
	cartId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(err.Error()))
		return
	}

	cartProducts, err := api.cartProductSvc.GetAll(cartId)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	data, err := json.Marshal(cartProducts)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(data)
	return
}
