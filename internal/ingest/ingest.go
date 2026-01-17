package ingest

import (
	"github.com/heyayush09/beepmon/internal/repositories"
	"fmt"
)

// ProcessPayload handles the raw webhook payload with atomic transaction semantics
func ProcessPayload(body []byte) error {
	// Detect & parse
	alerts, err := detectAndParse(body)
	if err != nil {
		return err // parsing errors bubble up
	}

	if len(alerts) == 0 {
		return NewIngestError("unknown", "no_alerts", fmt.Errorf("no alerts to ingest"))
	}

	// Begin atomic ingestion
	repo := repositories.NewAlertRepository()
	tx, err := repo.Begin()
	if err != nil {
		return NewIngestError("system", "tx_begin_failed", fmt.Errorf("failed to begin transaction: %w", err))
	}

	// Ensure rollback on any failure
	defer func() {
		_ = tx.Rollback()
	}()

	// Ingest all alerts
	for _, alert := range alerts {
		if err = tx.Ingest(alert); err != nil {
			return NewIngestError(alert.Vendor, "ingest_failed", err)
		}
	}

	// Commit if all succeeded
	if err = tx.Commit(); err != nil {
		return NewIngestError("system", "tx_commit_failed", fmt.Errorf("commit failed: %w", err))
	}

	return nil
}
