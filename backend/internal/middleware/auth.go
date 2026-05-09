package middleware

import (
	"context"
	"net/http"

	"github.com/gl1n0m3c/accbuyer/internal/httpx"
	"github.com/gl1n0m3c/accbuyer/internal/store"
)

type ctxKey int

const userKey ctxKey = 1

func Auth(st *store.Store, cookieName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(cookieName)
			if err != nil || c.Value == "" {
				httpx.Error(w, http.StatusUnauthorized, "требуется вход")
				return
			}
			u, err := st.UserBySession(r.Context(), c.Value)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "сессия недействительна")
				return
			}
			ctx := context.WithValue(r.Context(), userKey, u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserFrom(ctx context.Context) (store.User, bool) {
	u, ok := ctx.Value(userKey).(store.User)
	return u, ok
}
