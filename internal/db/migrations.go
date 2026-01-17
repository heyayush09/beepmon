package db

import (
	"github.com/heyayush09/beepmon/internal/config"
	"github.com/heyayush09/beepmon/internal/dbmodels"
	"github.com/heyayush09/beepmon/internal/logger"
)

func Migrate(cfg *config.Config) {
	if cfg.DBType == "postgres" {
		logger.Info("DB Type is Postgres: Auto-migrations are disabled. Please apply 'db.sql' manually.")
		return
	}

	db := Get()

	logger.Info("Running migrations for SQLite")
	// Migrate all tables
	if err := db.AutoMigrate(&dbmodels.Alert{}, &dbmodels.AlertInstance{}); err != nil {
		logger.Error("Migration failed: %v", err)
		// exit on migration failure during startup
		panic(err)
	}
	logger.Info("Migrations completed successfully")
}
