package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gl1n0m3c/accbuyer/internal/httpx"
	"github.com/gl1n0m3c/accbuyer/internal/middleware"
	"github.com/gl1n0m3c/accbuyer/internal/store"
	"github.com/gl1n0m3c/accbuyer/internal/validate"
)

type registerBody struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type loginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *API) Register(w http.ResponseWriter, r *http.Request) {
	var body registerBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	email := validate.NormalizeEmail(body.Email)
	if err := validate.ValidateEmail(email); err != nil {
		httpx.Error(w, http.StatusBadRequest, "email и пароль (мин. 8 символов) обязательны")
		return
	}
	if err := validate.ValidatePassword(body.Password); err != nil {
		httpx.Error(w, http.StatusBadRequest, "email и пароль (мин. 8 символов) обязательны")
		return
	}
	name := strings.TrimSpace(body.DisplayName)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	u, err := a.st.CreateUser(r.Context(), email, body.Password, name)
	if err == store.ErrEmailTaken {
		httpx.Error(w, http.StatusConflict, "email уже зарегистрирован")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка регистрации")
		return
	}
	httpx.JSON(w, http.StatusCreated, u)
}

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	var body loginBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	u, err := a.st.Authenticate(r.Context(), validate.NormalizeEmail(body.Email), body.Password)
	if err == store.ErrInvalidCredentials {
		httpx.Error(w, http.StatusUnauthorized, "неверный email или пароль")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка входа")
		return
	}
	token, err := newToken()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка сессии")
		return
	}
	exp := time.Now().Add(a.cfg.SessionTTL())
	if err := a.st.CreateSession(r.Context(), u.ID, token, exp); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ошибка сессии")
		return
	}
	setSessionCookie(w, a.cfg.CookieSecure, token, exp)
	httpx.JSON(w, http.StatusOK, u)
}

func (a *API) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		_ = a.st.DeleteSession(r.Context(), c.Value)
	}
	clearSessionCookie(w, a.cfg.CookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "требуется вход")
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func setSessionCookie(w http.ResponseWriter, secure bool, token string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		Expires:  exp,
	})
}

func clearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
		MaxAge:   -1,
	})
}
