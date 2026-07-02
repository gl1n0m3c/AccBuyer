package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gl1n0m3c/accbuyer/internal/httpx"
	"github.com/gl1n0m3c/accbuyer/internal/middleware"
	"github.com/gl1n0m3c/accbuyer/internal/store"
	"github.com/gl1n0m3c/accbuyer/internal/validate"
	"github.com/go-chi/chi/v5"
)

type createPurchaseBody struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	PickupNote  string `json:"pickup_note"`
	DeadlineAt  string `json:"deadline_at"`
}

type statusBody struct {
	Status string `json:"status"`
}

func (a *API) ListPurchases(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	list, err := a.st.ListPurchases(r.Context(), status)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка")
		return
	}
	if list == nil {
		list = []store.Purchase{}
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (a *API) GetPurchase(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, err := a.st.GetPurchase(r.Context(), id)
	if err == store.ErrPurchaseNotFound {
		httpx.Error(w, http.StatusNotFound, "закупка не найдена")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка")
		return
	}
	httpx.JSON(w, http.StatusOK, p)
}

func (a *API) CreatePurchase(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	var body createPurchaseBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	title := strings.TrimSpace(body.Title)
	if err := validate.ValidatePurchaseTitle(title); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	var deadline *time.Time
	if body.DeadlineAt != "" {
		t, err := time.Parse(time.RFC3339, body.DeadlineAt)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "deadline_at в формате RFC3339")
			return
		}
		deadline = &t
	}
	p, err := a.st.CreatePurchase(r.Context(), u.ID, title, body.Description, body.PickupNote, deadline)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка создания")
		return
	}
	httpx.JSON(w, http.StatusCreated, p)
}

func (a *API) SetPurchaseStatus(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	id := chi.URLParam(r, "id")
	var body statusBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	status := strings.TrimSpace(body.Status)
	if err := validate.ValidateStatus(status); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.st.SetPurchaseStatus(r.Context(), id, u.ID, status); err != nil {
		if err == store.ErrForbidden {
			httpx.Error(w, http.StatusForbidden, "только организатор")
			return
		}
		if strings.Contains(err.Error(), "insufficient stock") {
			httpx.Error(w, http.StatusConflict, err.Error())
			return
		}
		if strings.Contains(err.Error(), "invalid status") {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	p, _ := a.st.GetPurchase(r.Context(), id)
	httpx.JSON(w, http.StatusOK, p)
}

func (a *API) DeletePurchase(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	id := chi.URLParam(r, "id")
	if err := a.st.DeletePurchase(r.Context(), id, u.ID); err != nil {
		if err == store.ErrForbidden {
			httpx.Error(w, http.StatusForbidden, "только организатор")
			return
		}
		if err == store.ErrPurchaseNotFound {
			httpx.Error(w, http.StatusNotFound, "закупка не найдена")
			return
		}
		if err == store.ErrPurchaseNotDeletable {
			httpx.Error(w, http.StatusConflict, "удаление доступно только для draft и cancelled")
			return
		}
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
