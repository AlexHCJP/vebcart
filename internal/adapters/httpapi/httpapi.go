package httpapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"vebinar22/internal/ports"
)

type HttpApi struct {
	cartProductSvc ports.CartProductService
}

func NewHttpApi(cartProductSvc ports.CartProductService) *HttpApi {
	return &HttpApi{
		cartProductSvc: cartProductSvc,
	}
}

func (api *HttpApi) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /cart/product", loghttp(api.CreateProduct))
	mux.HandleFunc("DELETE /cart/product", loghttp(api.DeleteProduct))
	mux.HandleFunc("PATCH /cart/product", loghttp(api.ChangeCountProduct))
	mux.HandleFunc("GET /cart/{id}/product", loghttp(api.GetProductFromCart))
}

func loghttp(fu func(w http.ResponseWriter, r *http.Request)) func(w http.ResponseWriter, r *http.Request) {

	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("HTTP", "Method", r.Method, "URL", r.URL.Path)
		fu(w, r)
	}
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

func (api *HttpApi) CreateProduct(w http.ResponseWriter, r *http.Request) {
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

func (api *HttpApi) DeleteProduct(w http.ResponseWriter, r *http.Request) {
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

func (api *HttpApi) ChangeCountProduct(w http.ResponseWriter, r *http.Request) {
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

func (api *HttpApi) GetProductFromCart(w http.ResponseWriter, r *http.Request) {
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
