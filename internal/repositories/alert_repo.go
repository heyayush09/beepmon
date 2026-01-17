package repositories

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/heyayush09/beepmon/internal/db"
	"github.com/heyayush09/beepmon/internal/dbmodels"
	"github.com/heyayush09/beepmon/internal/logger"
	"github.com/heyayush09/beepmon/internal/types"
)

type AlertRepository struct {
	db *gorm.DB
}

func NewAlertRepository() *AlertRepository {
	return &AlertRepository{
		db: db.Get(),
	}
}

// AlertTx is a transactional repository session
type AlertTx struct {
	tx *gorm.DB
}

// Starts a new transaction
func (r *AlertRepository) Begin() (*AlertTx, error) {
	tx := r.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &AlertTx{tx: tx}, nil
}

// Commits the transaction
func (atx *AlertTx) Commit() error {
	return atx.tx.Commit().Error
}

// Rolls back the transaction
func (atx *AlertTx) Rollback() error {
	return atx.tx.Rollback().Error
}

// Atomic ingestion of a single alert within the transaction
func (atx *AlertTx) Ingest(norm *types.NormalizedAlert) error {
	tx := atx.tx
	var alert dbmodels.Alert

	// Check if Alert exists by Fingerprint
	result := tx.Where("fingerprint = ?", norm.Fingerprint).First(&alert)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {

			labelsJSON, _ := json.Marshal(norm.Labels)
			alert = dbmodels.Alert{
				ID:          uuid.New().String(),
				Fingerprint: norm.Fingerprint,
				Vendor:      norm.Vendor,
				Name:        norm.DisplayName,
				Labels:      string(labelsJSON),
			}
			if err := tx.Create(&alert).Error; err != nil {
				logger.Error("Failed to create alert entity: %v", err)
				return err
			}
		} else {
			return result.Error
		}
	}

	// Create Alert Instance
	annotationsJSON, _ := json.Marshal(norm.Annotations)
	instance := dbmodels.AlertInstance{
		ID:          uuid.New().String(),
		AlertID:     alert.ID,
		Status:      string(norm.Status),
		Severity:    norm.Severity,
		Description: norm.Description,
		Annotations: string(annotationsJSON),

		StartsAt:   norm.StartsAt,
		EndsAt:     norm.EndsAt,
		ReceivedAt: time.Now().UTC(),
	}

	if err := tx.Create(&instance).Error; err != nil {
		logger.Error("Failed to create alert instance: %v", err)
		return err
	}

	return nil
}
