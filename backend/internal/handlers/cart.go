package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gl1n0m3c/accbuyer/internal/httpx"
	"github.com/gl1n0m3c/accbuyer/internal/middleware"
	"github.com/gl1n0m3c/accbuyer/internal/store"
	"github.com/gl1n0m3c/accbuyer/internal/validate"
	"github.com/go-chi/chi/v5"
)

type cartItemBody struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

func (a *API) GetMyCart(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	purchaseID := chi.URLParam(r, "id")
	cart, err := a.st.GetCart(r.Context(), purchaseID, u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка корзины")
		return
	}
	if cart.Items == nil {
		cart.Items = []store.CartItem{}
	}
	httpx.JSON(w, http.StatusOK, cart)
}

func (a *API) SetCartItem(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	purchaseID := chi.URLParam(r, "id")
	var body cartItemBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if body.ProductID == "" {
		httpx.Error(w, http.StatusBadRequest, "product_id обязателен")
		return
	}
	if err := validate.ValidateCartQuantity(body.Quantity); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, check, err := a.st.SetCartItem(r.Context(), purchaseID, u.ID, body.ProductID, body.Quantity)
	if err == store.ErrPurchaseClosed {
		httpx.Error(w, http.StatusConflict, "закупка не принимает заявки")
		return
	}
	if err == store.ErrInsufficientStock {
		httpx.JSON(w, http.StatusConflict, map[string]any{
			"detail": "недостаточно на складе",
			"stock":  check,
		})
		return
	}
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "conn busy") {
			msg = "ошибка БД: повторите запрос"
		}
		httpx.Error(w, http.StatusBadRequest, msg)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"item": item, "stock": check})
}

func (a *API) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	purchaseID := chi.URLParam(r, "id")
	productID := chi.URLParam(r, "productId")
	if err := a.st.RemoveCartItem(r.Context(), purchaseID, u.ID, productID); err != nil {
		if err == store.ErrPurchaseClosed {
			httpx.Error(w, http.StatusConflict, "закупка закрыта")
			return
		}
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseIntQuery(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return def
	}
	return n
}
