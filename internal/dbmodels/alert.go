package dbmodels

import (
	"time"
)

type Alert struct {
	ID          string `gorm:"primaryKey;type:text;not null"` // UUID
	Fingerprint string `gorm:"uniqueIndex;type:text;not null"`
	Vendor      string `gorm:"index;type:text;not null"`
	Name        string `gorm:"type:text;not null"`
	Labels      string `gorm:"type:text"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Alert) TableName() string {
	return "alerts"
}

type AlertInstance struct {
	ID          string    `gorm:"primaryKey;type:text;not null"` // UUID
	AlertID     string    `gorm:"index;type:text;not null"`      // Foreign Key (UUID)
	Status      string    `gorm:"type:text"`
	Severity    string    `gorm:"type:text"`
	Description string    `gorm:"type:text"`
	Annotations string    `gorm:"type:text"`
	StartsAt    time.Time `gorm:"not null"`
	EndsAt      *time.Time
	ReceivedAt  time.Time
}

func (AlertInstance) TableName() string {
	return "alert_instances"
}
