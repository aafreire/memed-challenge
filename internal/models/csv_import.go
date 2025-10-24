package models

import (
	"time"

	"gorm.io/datatypes"
)

type CSVImport struct {
	Shared
	Filename      string         `json:"filename" gorm:"size:255;not null"`
	Status        string         `json:"status" gorm:"size:50;not null;index:idx_csv_imports_status"`
	TotalRows     int            `json:"total_rows"`
	ProcessedRows int            `json:"processed_rows" gorm:"default:0"`
	FailedRows    int            `json:"failed_rows" gorm:"default:0"`
	ErrorDetails  datatypes.JSON `json:"error_details,omitempty" gorm:"type:jsonb"`
	StartedAt     *time.Time     `json:"started_at,omitempty"`
	CompletedAt   *time.Time     `json:"completed_at,omitempty"`
}

func (CSVImport) TableName() string {
	return "csv_imports"
}

const (
	CSVImportStatusPending    = "pending"
	CSVImportStatusProcessing = "processing"
	CSVImportStatusCompleted  = "completed"
	CSVImportStatusFailed     = "failed"
)

func IsValidCSVImportStatus(status string) bool {
	switch status {
	case CSVImportStatusPending, CSVImportStatusProcessing, CSVImportStatusCompleted, CSVImportStatusFailed:
		return true
	default:
		return false
	}
}

func (c *CSVImport) IsPending() bool {
	return c.Status == CSVImportStatusPending
}

func (c *CSVImport) IsProcessing() bool {
	return c.Status == CSVImportStatusProcessing
}

func (c *CSVImport) IsCompleted() bool {
	return c.Status == CSVImportStatusCompleted
}

func (c *CSVImport) IsFailed() bool {
	return c.Status == CSVImportStatusFailed
}

func (c *CSVImport) IsFinished() bool {
	return c.IsCompleted() || c.IsFailed()
}

func (c *CSVImport) MarkAsProcessing() {
	c.Status = CSVImportStatusProcessing
	now := time.Now()
	c.StartedAt = &now
}

func (c *CSVImport) MarkAsCompleted() {
	c.Status = CSVImportStatusCompleted
	now := time.Now()
	c.CompletedAt = &now
}

func (c *CSVImport) MarkAsFailed() {
	c.Status = CSVImportStatusFailed
	now := time.Now()
	c.CompletedAt = &now
}

func (c *CSVImport) GetDuration() *time.Duration {
	if c.StartedAt == nil || c.CompletedAt == nil {
		return nil
	}
	duration := c.CompletedAt.Sub(*c.StartedAt)
	return &duration
}

func (c *CSVImport) GetProgressPercentage() float64 {
	if c.TotalRows == 0 {
		return 0
	}
	return (float64(c.ProcessedRows) / float64(c.TotalRows)) * 100
}
