package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	"gorm.io/datatypes"

	"memed/internal/models"
)

func TestToCSVImportStatusResponse(t *testing.T) {
	now := time.Now()
	startedAt := now.Add(-5 * time.Minute)
	completedAt := now

	testID := uuid.Must(uuid.NewV4())

	csvImport := &models.CSVImport{
		Shared: models.Shared{
			ID:        testID,
			CreatedAt: now.Add(-10 * time.Minute),
		},
		Filename:      "test.csv",
		Status:        models.CSVImportStatusCompleted,
		TotalRows:     1000,
		ProcessedRows: 950,
		FailedRows:    50,
		StartedAt:     &startedAt,
		CompletedAt:   &completedAt,
	}

	errors := []RowError{
		{Row: 10, Error: "invalid user_id"},
		{Row: 20, Error: "invalid JSON"},
	}
	errorJSON, _ := json.Marshal(errors)
	csvImport.ErrorDetails = datatypes.JSON(errorJSON)

	response := ToCSVImportStatusResponse(csvImport)

	if response.ID != testID.String() {
		t.Errorf("ID = %v, want %v", response.ID, testID.String())
	}
	if response.Filename != "test.csv" {
		t.Errorf("Filename = %v, want test.csv", response.Filename)
	}
	if response.Status != models.CSVImportStatusCompleted {
		t.Errorf("Status = %v, want %v", response.Status, models.CSVImportStatusCompleted)
	}
	if response.TotalRows != 1000 {
		t.Errorf("TotalRows = %v, want 1000", response.TotalRows)
	}
	if response.ProcessedRows != 950 {
		t.Errorf("ProcessedRows = %v, want 950", response.ProcessedRows)
	}
	if response.FailedRows != 50 {
		t.Errorf("FailedRows = %v, want 50", response.FailedRows)
	}
	if response.StartedAt == nil || !response.StartedAt.Equal(startedAt) {
		t.Errorf("StartedAt = %v, want %v", response.StartedAt, startedAt)
	}
	if response.CompletedAt == nil || !response.CompletedAt.Equal(completedAt) {
		t.Errorf("CompletedAt = %v, want %v", response.CompletedAt, completedAt)
	}
	if response.Duration == nil {
		t.Error("Duration should not be nil")
	}
	if len(response.ErrorDetails) != 2 {
		t.Errorf("ErrorDetails length = %v, want 2", len(response.ErrorDetails))
	}
}

func TestToCSVImportStatusResponse_NoErrorDetails(t *testing.T) {
	csvImport := &models.CSVImport{
		Shared: models.Shared{
			ID:        uuid.Must(uuid.NewV4()),
			CreatedAt: time.Now(),
		},
		Filename: "test.csv",
		Status:   models.CSVImportStatusPending,
	}

	response := ToCSVImportStatusResponse(csvImport)

	if response.ErrorDetails != nil {
		t.Errorf("ErrorDetails should be nil, got %v", response.ErrorDetails)
	}
	if response.Duration != nil {
		t.Errorf("Duration should be nil, got %v", response.Duration)
	}
}

func TestToCSVImportUploadResponse(t *testing.T) {
	testID := uuid.Must(uuid.NewV4())
	csvImport := &models.CSVImport{
		Shared: models.Shared{
			ID: testID,
		},
		Status: models.CSVImportStatusPending,
	}

	response := ToCSVImportUploadResponse(csvImport)

	if response.ImportID != testID.String() {
		t.Errorf("ImportID = %v, want %v", response.ImportID, testID.String())
	}
	if response.Status != models.CSVImportStatusPending {
		t.Errorf("Status = %v, want %v", response.Status, models.CSVImportStatusPending)
	}

	expectedURL := "/api/v1/csv-imports/" + testID.String()
	if response.StatusURL != expectedURL {
		t.Errorf("StatusURL = %v, want %v", response.StatusURL, expectedURL)
	}
}

func TestToCSVImportListResponse(t *testing.T) {
	imports := []models.CSVImport{
		{
			Shared: models.Shared{
				ID:        uuid.Must(uuid.NewV4()),
				CreatedAt: time.Now(),
			},
			Filename: "test1.csv",
			Status:   models.CSVImportStatusCompleted,
		},
		{
			Shared: models.Shared{
				ID:        uuid.Must(uuid.NewV4()),
				CreatedAt: time.Now(),
			},
			Filename: "test2.csv",
			Status:   models.CSVImportStatusPending,
		},
	}

	pagination := &PaginationMetadata{
		Total:   2,
		Limit:   10,
		Offset:  0,
		HasMore: false,
	}

	response := ToCSVImportListResponse(imports, pagination)

	if len(response.Imports) != 2 {
		t.Errorf("Imports length = %v, want 2", len(response.Imports))
	}
	if response.Pagination.Total != 2 {
		t.Errorf("Pagination.Total = %v, want 2", response.Pagination.Total)
	}
	if response.Imports[0].Filename != "test1.csv" {
		t.Errorf("First import filename = %v, want test1.csv", response.Imports[0].Filename)
	}
}

func TestToCSVImportListResponse_Empty(t *testing.T) {
	imports := []models.CSVImport{}
	pagination := &PaginationMetadata{
		Total:   0,
		Limit:   10,
		Offset:  0,
		HasMore: false,
	}

	response := ToCSVImportListResponse(imports, pagination)

	if len(response.Imports) != 0 {
		t.Errorf("Imports length = %v, want 0", len(response.Imports))
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{
			name:     "seconds only",
			duration: 45 * time.Second,
			expected: "45s",
		},
		{
			name:     "minutes and seconds",
			duration: 2*time.Minute + 30*time.Second,
			expected: "2m 30s",
		},
		{
			name:     "hours and minutes",
			duration: 1*time.Hour + 15*time.Minute + 30*time.Second,
			expected: "1h 15m",
		},
		{
			name:     "exactly 1 minute",
			duration: 1 * time.Minute,
			expected: "1m 0s",
		},
		{
			name:     "exactly 1 hour",
			duration: 1 * time.Hour,
			expected: "1h 0m",
		},
		{
			name:     "2 hours 30 minutes",
			duration: 2*time.Hour + 30*time.Minute,
			expected: "2h 30m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatDuration(tt.duration)
			if result != tt.expected {
				t.Errorf("formatDuration(%v) = %v, want %v", tt.duration, result, tt.expected)
			}
		})
	}
}
