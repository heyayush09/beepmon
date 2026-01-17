package main

import (
	"net/http"
	"os"

	"github.com/heyayush09/beepmon/internal/config"
	"github.com/heyayush09/beepmon/internal/db"
	"github.com/heyayush09/beepmon/internal/logger"
	"github.com/heyayush09/beepmon/internal/routes"
	"github.com/heyayush09/beepmon/internal/version"
)

func main() {

	cfg := config.Load()

	logger.Init(cfg.LogLevel)
	logger.Info("Starting beepmon v%s in %s mode", version.Version, cfg.Env)

	db.Init(cfg)
	db.Migrate(cfg)

	r := routes.NewRouter(cfg)
	addr := ":" + cfg.ServerPort
	logger.Info("Server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Error("Server failed to start: %v", err)
		os.Exit(1)
	}
}
