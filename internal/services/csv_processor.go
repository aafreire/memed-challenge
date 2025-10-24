package services

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/gofrs/uuid/v5"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
	"gorm.io/gorm"

	"memed/internal/dto"
	"memed/internal/models"
)

type CSVRow struct {
	RowNumber        int
	UserID           string
	SegmentationType string
	SegmentationName string
	Data             string
}

type CSVProcessorConfig struct {
	BatchSize       int
	WorkerCount     int
	MaxErrorsStored int
}

type CSVProcessor struct {
	db     *gorm.DB
	config CSVProcessorConfig
}

func NewCSVProcessor(db *gorm.DB, config CSVProcessorConfig) *CSVProcessor {
	if config.BatchSize <= 0 {
		config.BatchSize = 1000
	}
	if config.WorkerCount <= 0 {
		config.WorkerCount = 4
	}
	if config.MaxErrorsStored <= 0 {
		config.MaxErrorsStored = 100
	}

	return &CSVProcessor{
		db:     db,
		config: config,
	}
}

func (p *CSVProcessor) ProcessCSVFile(ctx context.Context, importID uuid.UUID, filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	decoder := charmap.ISO8859_1.NewDecoder()
	transformedReader := transform.NewReader(file, decoder)

	reader := csv.NewReader(transformedReader)
	reader.ReuseRecord = true
	reader.LazyQuotes = true

	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("failed to read CSV header: %w", err)
	}

	if err := p.validateHeader(header); err != nil {
		return fmt.Errorf("invalid CSV header: %w", err)
	}

	rawRowsChan := make(chan CSVRow, p.config.BatchSize)
	validRowsChan := make(chan models.Segmentation, p.config.BatchSize)
	errorsChan := make(chan dto.RowError, p.config.MaxErrorsStored)

	var wg sync.WaitGroup
	var processingErr error
	var processingMu sync.Mutex

	stats := struct {
		mu            sync.Mutex
		totalRows     int
		processedRows int
		failedRows    int
	}{}

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(rawRowsChan)

		rowNum := 1
		for {
			record, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				processingMu.Lock()
				processingErr = fmt.Errorf("failed to read CSV row %d: %w", rowNum, err)
				processingMu.Unlock()
				return
			}

			rowNum++
			stats.mu.Lock()
			stats.totalRows++
			stats.mu.Unlock()

			select {
			case rawRowsChan <- CSVRow{
				RowNumber:        rowNum,
				UserID:           record[0],
				SegmentationType: record[1],
				SegmentationName: record[2],
				Data:             record[3],
			}:
			case <-ctx.Done():
				return
			}
		}
	}()

	var validatorWg sync.WaitGroup
	for i := 0; i < p.config.WorkerCount; i++ {
		validatorWg.Add(1)
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer validatorWg.Done()
			p.validateWorker(ctx, importID, rawRowsChan, validRowsChan, errorsChan, &stats)
		}()
	}

	go func() {
		validatorWg.Wait()
		close(validRowsChan)

		stats.mu.Lock()
		totalRows := stats.totalRows
		stats.mu.Unlock()

		if err := p.updateTotalRows(ctx, importID, totalRows); err != nil {
			processingMu.Lock()
			if processingErr == nil {
				processingErr = fmt.Errorf("failed to update total rows: %w", err)
			}
			processingMu.Unlock()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := p.batchInserter(ctx, importID, validRowsChan, &stats); err != nil {
			processingMu.Lock()
			processingErr = err
			processingMu.Unlock()
		}
	}()

	collectedErrors := make([]dto.RowError, 0, p.config.MaxErrorsStored)
	var errorCollectorWg sync.WaitGroup
	errorCollectorWg.Add(1)
	go func() {
		defer errorCollectorWg.Done()
		for err := range errorsChan {
			if len(collectedErrors) < p.config.MaxErrorsStored {
				collectedErrors = append(collectedErrors, err)
			}
		}
	}()

	wg.Wait()

	close(errorsChan)

	errorCollectorWg.Wait()

	if processingErr != nil {
		return processingErr
	}

	return p.updateFinalStatus(ctx, importID, stats.totalRows, stats.processedRows, stats.failedRows, collectedErrors)
}

func (p *CSVProcessor) validateHeader(header []string) error {
	expectedHeaders := []string{"user_id", "segmentation_type", "segmentation_name", "data"}

	if len(header) != len(expectedHeaders) {
		return fmt.Errorf("expected %d columns, got %d", len(expectedHeaders), len(header))
	}

	for i, expected := range expectedHeaders {
		if header[i] != expected {
			return fmt.Errorf("column %d: expected %q, got %q", i, expected, header[i])
		}
	}

	return nil
}

func (p *CSVProcessor) validateWorker(
	ctx context.Context,
	importID uuid.UUID,
	rawRowsChan <-chan CSVRow,
	validRowsChan chan<- models.Segmentation,
	errorsChan chan<- dto.RowError,
	stats *struct {
		mu            sync.Mutex
		totalRows     int
		processedRows int
		failedRows    int
	},
) {
	const failedBatchSize = 100
	localFailedCount := 0

	defer func() {
		if localFailedCount > 0 {
			_ = p.updateFailedRows(ctx, importID, localFailedCount)
		}
	}()

	for {
		select {
		case row, ok := <-rawRowsChan:
			if !ok {
				return
			}

			seg, err := p.validateRow(row)
			if err != nil {
				select {
				case errorsChan <- dto.RowError{
					Row:   row.RowNumber,
					Error: err.Error(),
				}:
				default:
				}

				stats.mu.Lock()
				stats.failedRows++
				stats.mu.Unlock()

				localFailedCount++

				if localFailedCount >= failedBatchSize {
					_ = p.updateFailedRows(ctx, importID, localFailedCount)
					localFailedCount = 0
				}

				continue
			}

			select {
			case validRowsChan <- *seg:
			case <-ctx.Done():
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

func (p *CSVProcessor) validateRow(row CSVRow) (*models.Segmentation, error) {

	userID, err := strconv.Atoi(row.UserID)
	if err != nil || userID <= 0 {
		return nil, fmt.Errorf("user_id must be a positive integer")
	}

	if len(row.SegmentationType) == 0 || len(row.SegmentationType) > 100 {
		return nil, fmt.Errorf("segmentation_type must be 1-100 characters")
	}

	if len(row.SegmentationName) == 0 || len(row.SegmentationName) > 255 {
		return nil, fmt.Errorf("segmentation_name must be 1-255 characters")
	}

	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(row.Data), &jsonData); err != nil {
		return nil, fmt.Errorf("data must be valid JSON: %w", err)
	}


	seg := &models.Segmentation{
		UserID:           userID,
		SegmentationType: row.SegmentationType,
		SegmentationName: row.SegmentationName,
		Data:             []byte(row.Data),
	}

	return seg, nil
}

func (p *CSVProcessor) batchInserter(
	ctx context.Context,
	importID uuid.UUID,
	validRowsChan <-chan models.Segmentation,
	stats *struct {
		mu            sync.Mutex
		totalRows     int
		processedRows int
		failedRows    int
	},
) error {
	batch := make([]models.Segmentation, 0, p.config.BatchSize)

	for seg := range validRowsChan {
		batch = append(batch, seg)

		if len(batch) >= p.config.BatchSize {
			if err := p.insertBatch(ctx, batch); err != nil {
				return fmt.Errorf("failed to insert batch: %w", err)
			}

			batchSize := len(batch)
			stats.mu.Lock()
			stats.processedRows += batchSize
			stats.mu.Unlock()

			if err := p.updateProcessedRows(ctx, importID, batchSize); err != nil {
				return fmt.Errorf("failed to update processed rows: %w", err)
			}

			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		if err := p.insertBatch(ctx, batch); err != nil {
			return fmt.Errorf("failed to insert final batch: %w", err)
		}

		batchSize := len(batch)
		stats.mu.Lock()
		stats.processedRows += batchSize
		stats.mu.Unlock()

		if err := p.updateProcessedRows(ctx, importID, batchSize); err != nil {
			return fmt.Errorf("failed to update processed rows: %w", err)
		}
	}

	return nil
}

func (p *CSVProcessor) insertBatch(ctx context.Context, batch []models.Segmentation) error {
	return p.db.WithContext(ctx).CreateInBatches(batch, len(batch)).Error
}

func (p *CSVProcessor) updateTotalRows(ctx context.Context, importID uuid.UUID, totalRows int) error {
	return p.db.WithContext(ctx).Model(&models.CSVImport{}).
		Where("id = ?", importID).
		Update("total_rows", totalRows).Error
}

func (p *CSVProcessor) updateProcessedRows(ctx context.Context, importID uuid.UUID, increment int) error {
	return p.db.WithContext(ctx).Model(&models.CSVImport{}).
		Where("id = ?", importID).
		UpdateColumn("processed_rows", gorm.Expr("processed_rows + ?", increment)).Error
}

func (p *CSVProcessor) updateFailedRows(ctx context.Context, importID uuid.UUID, increment int) error {
	return p.db.WithContext(ctx).Model(&models.CSVImport{}).
		Where("id = ?", importID).
		UpdateColumn("failed_rows", gorm.Expr("failed_rows + ?", increment)).Error
}

func (p *CSVProcessor) updateFinalStatus(
	ctx context.Context,
	importID uuid.UUID,
	totalRows, processedRows, failedRows int,
	errors []dto.RowError,
) error {

	var finalStatus string
	if failedRows == totalRows && totalRows > 0 {

		finalStatus = models.CSVImportStatusFailed
	} else {

		finalStatus = models.CSVImportStatusCompleted
	}

	updateMap := map[string]interface{}{
		"status":       finalStatus,
		"completed_at": time.Now(),
	}

	if len(errors) > 0 {
		errorJSON, err := json.Marshal(errors)
		if err != nil {
			return fmt.Errorf("failed to marshal errors: %w", err)
		}
		updateMap["error_details"] = errorJSON
	}

	return p.db.WithContext(ctx).Model(&models.CSVImport{}).
		Where("id = ?", importID).
		Updates(updateMap).Error
}
