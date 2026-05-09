package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gl1n0m3c/accbuyer/internal/httpx"
	"github.com/gl1n0m3c/accbuyer/internal/middleware"
	"github.com/gl1n0m3c/accbuyer/internal/store"
	"github.com/jackc/pgx/v5"
)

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

func (a *API) CheckStock(w http.ResponseWriter, r *http.Request) {
	productID := r.URL.Query().Get("product_id")
	purchaseID := r.URL.Query().Get("purchase_id")
	qty := parseIntQuery(r, "quantity", 1)
	if productID == "" {
		httpx.Error(w, http.StatusBadRequest, "product_id обязателен")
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
