package models

import (
	"testing"
	"time"
)

func TestIsValidCSVImportStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   string
		expected bool
	}{
		{"pending is valid", CSVImportStatusPending, true},
		{"processing is valid", CSVImportStatusProcessing, true},
		{"completed is valid", CSVImportStatusCompleted, true},
		{"failed is valid", CSVImportStatusFailed, true},
		{"invalid status", "invalid", false},
		{"empty status", "", false},
		{"uppercase pending", "PENDING", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidCSVImportStatus(tt.status)
			if result != tt.expected {
				t.Errorf("IsValidCSVImportStatus(%q) = %v, want %v", tt.status, result, tt.expected)
			}
		})
	}
}

func TestCSVImport_StatusCheckers(t *testing.T) {
	tests := []struct {
		name   string
		status string
		checks map[string]bool
	}{
		{
			name:   "pending status",
			status: CSVImportStatusPending,
			checks: map[string]bool{
				"IsPending":    true,
				"IsProcessing": false,
				"IsCompleted":  false,
				"IsFailed":     false,
				"IsFinished":   false,
			},
		},
		{
			name:   "processing status",
			status: CSVImportStatusProcessing,
			checks: map[string]bool{
				"IsPending":    false,
				"IsProcessing": true,
				"IsCompleted":  false,
				"IsFailed":     false,
				"IsFinished":   false,
			},
		},
		{
			name:   "completed status",
			status: CSVImportStatusCompleted,
			checks: map[string]bool{
				"IsPending":    false,
				"IsProcessing": false,
				"IsCompleted":  true,
				"IsFailed":     false,
				"IsFinished":   true,
			},
		},
		{
			name:   "failed status",
			status: CSVImportStatusFailed,
			checks: map[string]bool{
				"IsPending":    false,
				"IsProcessing": false,
				"IsCompleted":  false,
				"IsFailed":     true,
				"IsFinished":   true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			csvImport := &CSVImport{Status: tt.status}

			if csvImport.IsPending() != tt.checks["IsPending"] {
				t.Errorf("IsPending() = %v, want %v", csvImport.IsPending(), tt.checks["IsPending"])
			}
			if csvImport.IsProcessing() != tt.checks["IsProcessing"] {
				t.Errorf("IsProcessing() = %v, want %v", csvImport.IsProcessing(), tt.checks["IsProcessing"])
			}
			if csvImport.IsCompleted() != tt.checks["IsCompleted"] {
				t.Errorf("IsCompleted() = %v, want %v", csvImport.IsCompleted(), tt.checks["IsCompleted"])
			}
			if csvImport.IsFailed() != tt.checks["IsFailed"] {
				t.Errorf("IsFailed() = %v, want %v", csvImport.IsFailed(), tt.checks["IsFailed"])
			}
			if csvImport.IsFinished() != tt.checks["IsFinished"] {
				t.Errorf("IsFinished() = %v, want %v", csvImport.IsFinished(), tt.checks["IsFinished"])
			}
		})
	}
}

func TestCSVImport_MarkAsProcessing(t *testing.T) {
	csvImport := &CSVImport{Status: CSVImportStatusPending}

	beforeMark := time.Now()
	csvImport.MarkAsProcessing()
	afterMark := time.Now()

	if csvImport.Status != CSVImportStatusProcessing {
		t.Errorf("Status = %v, want %v", csvImport.Status, CSVImportStatusProcessing)
	}

	if csvImport.StartedAt == nil {
		t.Error("StartedAt should not be nil")
	} else {
		if csvImport.StartedAt.Before(beforeMark) || csvImport.StartedAt.After(afterMark) {
			t.Errorf("StartedAt = %v, should be between %v and %v", csvImport.StartedAt, beforeMark, afterMark)
		}
	}
}

func TestCSVImport_MarkAsCompleted(t *testing.T) {
	csvImport := &CSVImport{Status: CSVImportStatusProcessing}

	beforeMark := time.Now()
	csvImport.MarkAsCompleted()
	afterMark := time.Now()

	if csvImport.Status != CSVImportStatusCompleted {
		t.Errorf("Status = %v, want %v", csvImport.Status, CSVImportStatusCompleted)
	}

	if csvImport.CompletedAt == nil {
		t.Error("CompletedAt should not be nil")
	} else {
		if csvImport.CompletedAt.Before(beforeMark) || csvImport.CompletedAt.After(afterMark) {
			t.Errorf("CompletedAt = %v, should be between %v and %v", csvImport.CompletedAt, beforeMark, afterMark)
		}
	}
}

func TestCSVImport_MarkAsFailed(t *testing.T) {
	csvImport := &CSVImport{Status: CSVImportStatusProcessing}

	beforeMark := time.Now()
	csvImport.MarkAsFailed()
	afterMark := time.Now()

	if csvImport.Status != CSVImportStatusFailed {
		t.Errorf("Status = %v, want %v", csvImport.Status, CSVImportStatusFailed)
	}

	if csvImport.CompletedAt == nil {
		t.Error("CompletedAt should not be nil")
	} else {
		if csvImport.CompletedAt.Before(beforeMark) || csvImport.CompletedAt.After(afterMark) {
			t.Errorf("CompletedAt = %v, should be between %v and %v", csvImport.CompletedAt, beforeMark, afterMark)
		}
	}
}

func TestCSVImport_GetDuration(t *testing.T) {
	tests := []struct {
		name        string
		startedAt   *time.Time
		completedAt *time.Time
		expectNil   bool
	}{
		{
			name:        "no started time",
			startedAt:   nil,
			completedAt: timePtr(time.Now()),
			expectNil:   true,
		},
		{
			name:        "no completed time",
			startedAt:   timePtr(time.Now()),
			completedAt: nil,
			expectNil:   true,
		},
		{
			name:        "both nil",
			startedAt:   nil,
			completedAt: nil,
			expectNil:   true,
		},
		{
			name:        "valid duration",
			startedAt:   timePtr(time.Now().Add(-5 * time.Minute)),
			completedAt: timePtr(time.Now()),
			expectNil:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			csvImport := &CSVImport{
				StartedAt:   tt.startedAt,
				CompletedAt: tt.completedAt,
			}

			duration := csvImport.GetDuration()

			if tt.expectNil {
				if duration != nil {
					t.Errorf("GetDuration() = %v, want nil", duration)
				}
			} else {
				if duration == nil {
					t.Error("GetDuration() = nil, want non-nil")
				} else if *duration < 0 {
					t.Errorf("GetDuration() = %v, should be positive", *duration)
				}
			}
		})
	}
}

func TestCSVImport_GetProgressPercentage(t *testing.T) {
	tests := []struct {
		name          string
		totalRows     int
		processedRows int
		expected      float64
	}{
		{"zero total", 0, 0, 0},
		{"zero processed", 100, 0, 0},
		{"50 percent", 100, 50, 50},
		{"100 percent", 100, 100, 100},
		{"25 percent", 1000, 250, 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			csvImport := &CSVImport{
				TotalRows:     tt.totalRows,
				ProcessedRows: tt.processedRows,
			}

			result := csvImport.GetProgressPercentage()
			if result != tt.expected {
				t.Errorf("GetProgressPercentage() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCSVImport_TableName(t *testing.T) {
	csvImport := CSVImport{}
	expected := "csv_imports"

	if csvImport.TableName() != expected {
		t.Errorf("TableName() = %v, want %v", csvImport.TableName(), expected)
	}
}

// Helper function to create time pointer
func timePtr(t time.Time) *time.Time {
	return &t
}
