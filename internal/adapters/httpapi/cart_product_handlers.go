package httpapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"vebinar22/internal/domain"
	"vebinar22/internal/ports"
	"vebinar22/pkg/pagination"
	"vebinar22/pkg/response"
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
	mux.HandleFunc("POST /cart/product", api.CreateProduct)
	mux.HandleFunc("DELETE /cart/product", api.DeleteProduct)
	mux.HandleFunc("PATCH /cart/product", api.ChangeCountProduct)
	mux.HandleFunc("GET /cart/{id}/product", api.GetProductFromCart)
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
		response.ErrorUnprocessable(w, nil)
		return
	}

	pp, err := pagination.OffsetPageParamsParse(r)
	if err != nil {
		slog.Info("paginated err", err)
		response.ErrorUnprocessable(w, nil)
		return
	}

	cartProducts, err := api.cartProductSvc.GetAll(cartId, pp)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "")
		return
	}

	response.OK(w, getProductFromCartResponse{Products: cartProducts})
	return
}

type getProductFromCartResponse struct {
	Products []domain.CartProduct `json:"products"`
}
