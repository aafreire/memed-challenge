package dto

import (
	"encoding/json"
	"fmt"
	"time"

	"memed/internal/models"
)

func ToCSVImportStatusResponse(csvImport *models.CSVImport) *CSVImportStatusResponse {
	response := &CSVImportStatusResponse{
		ID:            csvImport.ID.String(),
		Filename:      csvImport.Filename,
		Status:        csvImport.Status,
		TotalRows:     csvImport.TotalRows,
		ProcessedRows: csvImport.ProcessedRows,
		FailedRows:    csvImport.FailedRows,
		StartedAt:     csvImport.StartedAt,
		CompletedAt:   csvImport.CompletedAt,
		CreatedAt:     csvImport.CreatedAt,
	}


	if len(csvImport.ErrorDetails) > 0 {
		var errors []RowError
		if err := json.Unmarshal(csvImport.ErrorDetails, &errors); err == nil {
			response.ErrorDetails = errors
		}
	}


	if duration := csvImport.GetDuration(); duration != nil {
		durationStr := formatDuration(*duration)
		response.Duration = &durationStr
	}

	return response
}

func ToCSVImportUploadResponse(csvImport *models.CSVImport) *CSVImportUploadResponse {
	return &CSVImportUploadResponse{
		ImportID:  csvImport.ID.String(),
		Status:    csvImport.Status,
		StatusURL: fmt.Sprintf("/api/v1/csv-imports/%s", csvImport.ID.String()),
	}
}

func ToCSVImportListResponse(imports []models.CSVImport, pagination *PaginationMetadata) *CSVImportListResponse {
	response := &CSVImportListResponse{
		Imports:    make([]CSVImportStatusResponse, 0, len(imports)),
		Pagination: pagination,
	}

	for _, imp := range imports {
		response.Imports = append(response.Imports, *ToCSVImportStatusResponse(&imp))
	}

	return response
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}
