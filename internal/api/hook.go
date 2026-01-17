package api

import (
	"crypto/subtle"
	"io"
	"net/http"
	"strings"

	"github.com/heyayush09/beepmon/internal/config"
	"github.com/heyayush09/beepmon/internal/ingest"
	"github.com/heyayush09/beepmon/internal/logger"
)

type HookHandler struct {
	cfg *config.Config
}

func NewHookHandler(cfg *config.Config) *HookHandler {
	return &HookHandler{cfg: cfg}
}

func (h *HookHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	// Authentication
	if !h.authenticate(r) {
		logger.Warn("Authentication failed for request from %s", r.RemoteAddr)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Read Body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		logger.ErrorWithPayload("Failed to read body", body, err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Process
	if err := ingest.ProcessPayload(body); err != nil {
		logger.ErrorWithPayload("Ingestion failed: %v", body, err)
		http.Error(w, "Processing Failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("Accepted"))
}

func (h *HookHandler) authenticate(r *http.Request) bool {
	authHeader := r.Header.Get("Authorization")
	expectedToken := h.cfg.AuthToken
	isProd := h.cfg.Env == "prod"

	// Extract token if Bearer prefix is used
	token := authHeader
	if strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	}

	// PROD
	if isProd {
		// Require auth header
		if authHeader == "" {
			return false
		}
		// Validate token (constant time comparison)
		if subtle.ConstantTimeCompare([]byte(token), []byte(expectedToken)) != 1 {
			return false
		}
		return true
	}

	// NON-PROD
	// Auth is optional
	if authHeader != "" {
		// If provided, we check it and log warning if invalid, but allow
		if subtle.ConstantTimeCompare([]byte(token), []byte(expectedToken)) != 1 {
			logger.Warn("Invalid auth token in non-prod env (allowing request)")
			return true
		}
	}
	// If missing, allow
	return true
}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
