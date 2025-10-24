package controllers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/gofrs/uuid/v5"
	"gorm.io/gorm"

	"memed/config"
	"memed/helpers/adapter"
	"memed/internal/dto"
	"memed/internal/services"
)

type CSVImportController struct {
	service       services.CSVImportService
	processor     *services.CSVProcessor
	maxUploadSize int64
	tempDir       string
}

func NewCSVImportController(
	service services.CSVImportService,
	db *gorm.DB,
	config *config.Config,
) *CSVImportController {
	processorConfig := services.CSVProcessorConfig{
		BatchSize:       config.CSVProcessing.BatchSize,
		WorkerCount:     config.CSVProcessing.WorkerCount,
		MaxErrorsStored: config.CSVProcessing.MaxErrorsStored,
	}

	return &CSVImportController{
		service:       service,
		processor:     services.NewCSVProcessor(db, processorConfig),
		maxUploadSize: config.CSVProcessing.MaxFileSizeMB << 20,
		tempDir:       config.CSVProcessing.TempDir,
	}
}

func (c *CSVImportController) Upload(w http.ResponseWriter, r *http.Request) {

	contentType := r.Header.Get("Content-Type")
	if !strings.Contains(contentType, "multipart/form-data") {
		adapter.HTTPErrorResponse(w, http.StatusBadRequest, errors.New("Content-Type must be multipart/form-data"))
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, c.maxUploadSize)
	if err := r.ParseMultipartForm(c.maxUploadSize); err != nil {
		adapter.HTTPErrorResponse(w, http.StatusBadRequest, fmt.Errorf("file too large (max %d MB)", c.maxUploadSize>>20))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		adapter.HTTPErrorResponse(w, http.StatusBadRequest, errors.New("missing or invalid 'file' field"))
		return
	}
	defer file.Close()

	if filepath.Ext(header.Filename) != ".csv" {
		adapter.HTTPErrorResponse(w, http.StatusBadRequest, errors.New("file must have .csv extension"))
		return
	}

	csvImport, err := c.service.CreateImport(r.Context(), header.Filename)
	if err != nil {
		adapter.HTTPErrorResponse(w, http.StatusInternalServerError, fmt.Errorf("failed to create import: %w", err))
		return
	}

	tempFilePath, err := c.saveUploadedFile(file, csvImport.ID.String())
	if err != nil {
		adapter.HTTPErrorResponse(w, http.StatusInternalServerError, fmt.Errorf("failed to save file: %w", err))
		return
	}

	go c.processCSVAsync(context.Background(), csvImport.ID, tempFilePath)

	response := dto.ToCSVImportUploadResponse(csvImport)
	adapter.HTTPResponseWithPayload(w, response, http.StatusAccepted)
}

func (c *CSVImportController) GetStatus(w http.ResponseWriter, r *http.Request) {
	importIDStr := chi.URLParam(r, "import_id")

	importID, err := uuid.FromString(importIDStr)
	if err != nil {
		adapter.HTTPErrorResponse(w, http.StatusBadRequest, errors.New("invalid import_id"))
		return
	}

	response, err := c.service.GetImportStatus(r.Context(), importID)
	if err != nil {
		if err.Error() == "CSV import not found" {
			adapter.HTTPErrorResponse(w, http.StatusNotFound, err)
			return
		}
		adapter.HTTPErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	adapter.HTTPResponseWithPayload(w, response, http.StatusOK)
}

func (c *CSVImportController) ListImports(w http.ResponseWriter, r *http.Request) {
	params := parsePaginationParams(r)

	response, err := c.service.ListImports(r.Context(), params)
	if err != nil {
		adapter.HTTPErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	adapter.HTTPResponseWithPayload(w, response, http.StatusOK)
}

func (c *CSVImportController) saveUploadedFile(file io.Reader, importID string) (string, error) {
	if err := os.MkdirAll(c.tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	tempFilePath := filepath.Join(c.tempDir, importID+".csv")
	dest, err := os.Create(tempFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer dest.Close()

	if _, err := io.Copy(dest, file); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}

	return tempFilePath, nil
}

func (c *CSVImportController) processCSVAsync(ctx context.Context, importID uuid.UUID, filepath string) {
	defer os.Remove(filepath)

	if err := c.service.MarkAsProcessing(ctx, importID); err != nil {
		return
	}

	if err := c.processor.ProcessCSVFile(ctx, importID, filepath); err != nil {
		_ = c.service.MarkAsFailed(ctx, importID, []dto.RowError{
			{Row: 0, Error: err.Error()},
		})
		return
	}
}

func parsePaginationParams(r *http.Request) *dto.PaginationParams {
	params := &dto.PaginationParams{
		Limit:  100,
		Offset: 0,
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			params.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			params.Offset = offset
		}
	}

	return params
}
