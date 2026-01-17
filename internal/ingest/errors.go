package ingest

import (
	"fmt"
)

type IngestError struct {
	Vendor string
	Code   string
	Err    error
}

func (e *IngestError) Error() string {
	return fmt.Sprintf("[%s:%s] %v", e.Vendor, e.Code, e.Err)
}

// Helper to create IngestError
func NewIngestError(vendor, code string, err error) *IngestError {
	return &IngestError{Vendor: vendor, Code: code, Err: err}
}
