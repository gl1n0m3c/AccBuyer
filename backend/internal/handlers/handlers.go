package handlers

import (
	"github.com/gl1n0m3c/accbuyer/internal/config"
	"github.com/gl1n0m3c/accbuyer/internal/store"
)

const sessionCookie = "accbuyer_session"

type API struct {
	cfg config.Config
	st  *store.Store
}

func New(cfg config.Config, st *store.Store) *API {
	return &API{cfg: cfg, st: st}
}
