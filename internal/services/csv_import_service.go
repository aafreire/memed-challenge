package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gofrs/uuid/v5"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"memed/internal/dto"
	"memed/internal/models"
)

type CSVImportService interface {

	CreateImport(ctx context.Context, filename string) (*models.CSVImport, error)

	GetImportStatus(ctx context.Context, importID uuid.UUID) (*dto.CSVImportStatusResponse, error)

	ListImports(ctx context.Context, params *dto.PaginationParams) (*dto.CSVImportListResponse, error)

	UpdateProgress(ctx context.Context, importID uuid.UUID, processedRows, failedRows int) error

	MarkAsProcessing(ctx context.Context, importID uuid.UUID) error

	MarkAsCompleted(ctx context.Context, importID uuid.UUID) error

	MarkAsFailed(ctx context.Context, importID uuid.UUID, errorDetails []dto.RowError) error
}

type csvImportService struct {
	db *gorm.DB
}

func NewCSVImportService(db *gorm.DB) CSVImportService {
	return &csvImportService{db: db}
}

func (s *csvImportService) CreateImport(ctx context.Context, filename string) (*models.CSVImport, error) {
	csvImport := &models.CSVImport{
		Filename:      filename,
		Status:        models.CSVImportStatusPending,
		ProcessedRows: 0,
		FailedRows:    0,
	}

	if err := s.db.WithContext(ctx).Create(csvImport).Error; err != nil {
		return nil, fmt.Errorf("failed to create CSV import: %w", err)
	}

	return csvImport, nil
}

func (s *csvImportService) GetImportStatus(ctx context.Context, importID uuid.UUID) (*dto.CSVImportStatusResponse, error) {
	var csvImport models.CSVImport

	if err := s.db.WithContext(ctx).Where("id = ?", importID).First(&csvImport).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("CSV import not found")
		}
		return nil, fmt.Errorf("failed to get CSV import: %w", err)
	}

	return dto.ToCSVImportStatusResponse(&csvImport), nil
}

func (s *csvImportService) ListImports(ctx context.Context, params *dto.PaginationParams) (*dto.CSVImportListResponse, error) {

	if params == nil {
		params = &dto.PaginationParams{
			Limit:  100,
			Offset: 0,
		}
	}

	if params.Limit <= 0 {
		params.Limit = 100
	}

	if params.Limit > 1000 {
		params.Limit = 1000
	}

	if params.Offset < 0 {
		params.Offset = 0
	}

	var total int64
	if err := s.db.WithContext(ctx).Model(&models.CSVImport{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count imports: %w", err)
	}

	query := s.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(params.Offset).
		Limit(params.Limit + 1)

	var imports []models.CSVImport
	if err := query.Find(&imports).Error; err != nil {
		return nil, fmt.Errorf("failed to list imports: %w", err)
	}

	hasMore := len(imports) > params.Limit
	if hasMore {
		imports = imports[:params.Limit]
	}

	pagination := &dto.PaginationMetadata{
		Total:   int(total),
		Limit:   params.Limit,
		Offset:  params.Offset,
		HasMore: hasMore,
	}

	return dto.ToCSVImportListResponse(imports, pagination), nil
}

func (s *csvImportService) UpdateProgress(ctx context.Context, importID uuid.UUID, processedRows, failedRows int) error {
	result := s.db.WithContext(ctx).
		Model(&models.CSVImport{}).
		Where("id = ?", importID).
		Updates(map[string]interface{}{
			"processed_rows": processedRows,
			"failed_rows":    failedRows,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update progress: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("CSV import not found")
	}

	return nil
}

func (s *csvImportService) MarkAsProcessing(ctx context.Context, importID uuid.UUID) error {
	var csvImport models.CSVImport

	if err := s.db.WithContext(ctx).Where("id = ?", importID).First(&csvImport).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("CSV import not found")
		}
		return fmt.Errorf("failed to get CSV import: %w", err)
	}

	csvImport.MarkAsProcessing()

	if err := s.db.WithContext(ctx).Save(&csvImport).Error; err != nil {
		return fmt.Errorf("failed to mark as processing: %w", err)
	}

	return nil
}

func (s *csvImportService) MarkAsCompleted(ctx context.Context, importID uuid.UUID) error {
	var csvImport models.CSVImport

	if err := s.db.WithContext(ctx).Where("id = ?", importID).First(&csvImport).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("CSV import not found")
		}
		return fmt.Errorf("failed to get CSV import: %w", err)
	}

	csvImport.MarkAsCompleted()

	if err := s.db.WithContext(ctx).Save(&csvImport).Error; err != nil {
		return fmt.Errorf("failed to mark as completed: %w", err)
	}

	return nil
}

func (s *csvImportService) MarkAsFailed(ctx context.Context, importID uuid.UUID, errorDetails []dto.RowError) error {
	var csvImport models.CSVImport

	if err := s.db.WithContext(ctx).Where("id = ?", importID).First(&csvImport).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("CSV import not found")
		}
		return fmt.Errorf("failed to get CSV import: %w", err)
	}

	csvImport.MarkAsFailed()

	if len(errorDetails) > 0 {
		maxErrors := 100
		if len(errorDetails) > maxErrors {
			errorDetails = errorDetails[:maxErrors]
		}

		errorJSON, err := json.Marshal(errorDetails)
		if err != nil {
			return fmt.Errorf("failed to marshal error details: %w", err)
		}

		csvImport.ErrorDetails = datatypes.JSON(errorJSON)
	}

	if err := s.db.WithContext(ctx).Save(&csvImport).Error; err != nil {
		return fmt.Errorf("failed to mark as failed: %w", err)
	}

	return nil
}
