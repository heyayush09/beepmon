package types

import "time"

type AlertStatus string

const (
	AlertStatusFiring   AlertStatus = "firing"
	AlertStatusResolved AlertStatus = "resolved"
)

type NormalizedAlert struct {
	Fingerprint string
	Vendor      string
	DisplayName string
	Status      AlertStatus
	Description string
	Labels      map[string]string // Immutable identity used for fingerprinting
	StartsAt    time.Time

	// Optional
	Severity    string
	Annotations map[string]string // Mutable details
	EndsAt      *time.Time
}

type Alert struct {
	ID          string // UUID Primary Key
	Fingerprint string // Deduplication Key
	Vendor      string
	ExternalID  string
	Name        string
	Labels      map[string]string

	CreatedAt time.Time
	UpdatedAt time.Time
}

type AlertInstance struct {
	ID          string // UUID Primary Key
	AlertID     string // Foreign Key (UUID of Alert)
	Status      AlertStatus
	Severity    string
	Description string
	Annotations map[string]string // Mutable details
	StartsAt    time.Time
	EndsAt      *time.Time
	ReceivedAt  time.Time
}
