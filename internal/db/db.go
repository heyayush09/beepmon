package db

import (
	"fmt"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/heyayush09/beepmon/internal/config"
	log "github.com/heyayush09/beepmon/internal/logger"
)

var instance *gorm.DB

func Init(cfg *config.Config) {
	var dialect gorm.Dialector

	switch cfg.DBType {
	case "postgres":
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC search_path=%s",
			cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSchema)
		dialect = postgres.Open(dsn)
	case "sqlite":
		fallthrough
	default:
		dialect = sqlite.Open(cfg.DBPath)
	}

	db, err := gorm.Open(dialect, &gorm.Config{
		// This is default GORM logger for SQL queries
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Error("failed to connect database: %v", err)
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Error("failed to get sql db: %v", err)
		panic(err)
	}

	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetime) * time.Second)

	instance = db
}

func Get() *gorm.DB {
	if instance == nil {
		log.Error("Database not initialized. Call db.Init() first.")
		panic("Database not initialized")
	}
	return instance
}
