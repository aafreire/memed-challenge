package dto

import "time"

type CSVImportUploadResponse struct {
	ImportID  string `json:"import_id"`
	Status    string `json:"status"`
	StatusURL string `json:"status_url"`
}

type CSVImportStatusResponse struct {
	ID            string      `json:"id"`
	Filename      string      `json:"filename"`
	Status        string      `json:"status"`
	TotalRows     int         `json:"total_rows,omitempty"`
	ProcessedRows int         `json:"processed_rows"`
	FailedRows    int         `json:"failed_rows"`
	ErrorDetails  []RowError  `json:"error_details,omitempty"`
	StartedAt     *time.Time  `json:"started_at,omitempty"`
	CompletedAt   *time.Time  `json:"completed_at,omitempty"`
	CreatedAt     time.Time   `json:"created_at"`
	Duration      *string     `json:"duration,omitempty"`
}

type RowError struct {
	Row   int    `json:"row"`
	Error string `json:"error"`
}

type CSVImportListResponse struct {
	Imports    []CSVImportStatusResponse `json:"imports"`
	Pagination *PaginationMetadata       `json:"pagination,omitempty"`
}

type CSVValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
