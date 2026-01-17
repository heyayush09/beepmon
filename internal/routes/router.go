package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/heyayush09/beepmon/internal/api"
	"github.com/heyayush09/beepmon/internal/config"
)

func NewRouter(cfg *config.Config) *chi.Mux {
	r := chi.NewRouter()

	// Basic middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Handlers
	hookHandler := api.NewHookHandler(cfg)

	r.Get("/health", api.HealthCheck)
	r.Post("/hook", hookHandler.HandleWebhook)

	return r
}
