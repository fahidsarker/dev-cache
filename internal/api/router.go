package api

import (
	"net/http"

	"github.com/fahid/dev-cache/internal/config"
	"github.com/fahid/dev-cache/internal/store"
)

func NewRouter(s *store.Store, cfg config.Config) http.Handler {
	h := NewHandler(s, cfg)

	mux := http.NewServeMux()
	mux.HandleFunc("/_health", h.Health)
	mux.HandleFunc("/_stats", h.Stats)
	mux.HandleFunc("/", h.HandleKey)

	var handler http.Handler = mux
	handler = corsMiddleware(cfg.CORSOrigins)(handler)
	if cfg.Token != "" {
		handler = authMiddleware(cfg.Token)(handler)
	}

	return handler
}
