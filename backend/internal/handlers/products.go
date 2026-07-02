package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gl1n0m3c/accbuyer/internal/httpx"
	"github.com/gl1n0m3c/accbuyer/internal/middleware"
	"github.com/gl1n0m3c/accbuyer/internal/store"
	"github.com/gl1n0m3c/accbuyer/internal/validate"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type productBody struct {
	SKU         string `json:"sku"`
	Name        string `json:"name"`
	Description string `json:"description"`
	PriceCents  int    `json:"price_cents"`
	StockQty    int    `json:"stock_qty"`
}

func (a *API) ListProducts(w http.ResponseWriter, r *http.Request) {
	list, err := a.st.ListProducts(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка загрузки каталога")
		return
	}
	if list == nil {
		list = []store.Product{}
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (a *API) GetProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, err := a.st.GetProduct(r.Context(), id)
	if err == pgx.ErrNoRows {
		httpx.Error(w, http.StatusNotFound, "товар не найден")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка")
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

func (a *API) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var body productBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if err := validateProductBody(body); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := a.st.CreateProduct(r.Context(),
		strings.TrimSpace(body.SKU),
		strings.TrimSpace(body.Name),
		strings.TrimSpace(body.Description),
		body.PriceCents,
		body.StockQty,
	)
	if err == store.ErrSKUTaken {
		httpx.Error(w, http.StatusConflict, "sku уже существует")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка создания товара")
		return
	}
	httpx.JSON(w, http.StatusCreated, p)
}

func (a *API) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body productBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if err := validateProductBody(body); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := a.st.UpdateProduct(r.Context(), id,
		strings.TrimSpace(body.SKU),
		strings.TrimSpace(body.Name),
		strings.TrimSpace(body.Description),
		body.PriceCents,
		body.StockQty,
	)
	if err == store.ErrProductNotFound {
		httpx.Error(w, http.StatusNotFound, "товар не найден")
		return
	}
	if err == store.ErrSKUTaken {
		httpx.Error(w, http.StatusConflict, "sku уже существует")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка обновления товара")
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

func (a *API) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := a.st.DeleteProduct(r.Context(), id)
	if err == store.ErrProductNotFound {
		httpx.Error(w, http.StatusNotFound, "товар не найден")
		return
	}
	if err == store.ErrProductInUse {
		httpx.Error(w, http.StatusConflict, "товар используется в корзинах")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка удаления товара")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) CheckStock(w http.ResponseWriter, r *http.Request) {
	productID := r.URL.Query().Get("product_id")
	purchaseID := r.URL.Query().Get("purchase_id")
	qty := parseIntQuery(r, "quantity", 1)
	if productID == "" {
		httpx.Error(w, http.StatusBadRequest, "product_id обязателен")
		return
	}
	if err := validate.ValidateCartQuantity(qty); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	userID := ""
	if u, ok := middleware.UserFrom(r.Context()); ok {
		userID = u.ID
	}
	check, err := a.st.StockAvailability(r.Context(), productID, purchaseID, userID, qty)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, check)
}

func validateProductBody(body productBody) error {
	return validate.ValidateProductInput(body.SKU, body.Name, body.PriceCents, body.StockQty)
}
