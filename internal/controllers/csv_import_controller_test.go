package controllers

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofrs/uuid/v5"

	"memed/config"
	"memed/internal/dto"
	"memed/internal/models"
)
type MockCSVImportService struct {
	createImportFunc    func() error
	getImportStatusFunc func() (*dto.CSVImportStatusResponse, error)
	listImportsFunc     func() (*dto.CSVImportListResponse, error)
}

func (m *MockCSVImportService) CreateImport(ctx context.Context, filename string) (*models.CSVImport, error) {
	if m.createImportFunc != nil {
		err := m.createImportFunc()
		if err != nil {
			return nil, err
		}
	}
	return &models.CSVImport{
		Shared: models.Shared{
			ID: uuid.Must(uuid.NewV4()),
		},
		Filename: filename,
		Status:   models.CSVImportStatusPending,
	}, nil
}

func (m *MockCSVImportService) GetImportStatus(ctx context.Context, importID uuid.UUID) (*dto.CSVImportStatusResponse, error) {
	if m.getImportStatusFunc != nil {
		return m.getImportStatusFunc()
	}
	return &dto.CSVImportStatusResponse{
		ID:       importID.String(),
		Filename: "test.csv",
		Status:   models.CSVImportStatusPending,
	}, nil
}

func (m *MockCSVImportService) ListImports(ctx context.Context, params *dto.PaginationParams) (*dto.CSVImportListResponse, error) {
	if m.listImportsFunc != nil {
		return m.listImportsFunc()
	}
	return &dto.CSVImportListResponse{
		Imports: []dto.CSVImportStatusResponse{},
		Pagination: &dto.PaginationMetadata{
			Total:   0,
			Limit:   params.Limit,
			Offset:  params.Offset,
			HasMore: false,
		},
	}, nil
}

func (m *MockCSVImportService) UpdateProgress(ctx context.Context, importID uuid.UUID, processedRows, failedRows int) error {
	return nil
}

func (m *MockCSVImportService) MarkAsProcessing(ctx context.Context, importID uuid.UUID) error {
	return nil
}

func (m *MockCSVImportService) MarkAsCompleted(ctx context.Context, importID uuid.UUID) error {
	return nil
}

func (m *MockCSVImportService) MarkAsFailed(ctx context.Context, importID uuid.UUID, errorDetails []dto.RowError) error {
	return nil
}

func TestCSVImportController_Upload_Validation(t *testing.T) {
	th := NewTestHelper(t)

	tempDir := "/tmp/csv-imports-test"
	os.MkdirAll(tempDir, 0755)
	defer os.RemoveAll(tempDir)

	cfg := &config.Config{
		CSVProcessing: config.CSVProcessing{
			MaxFileSizeMB:   10,
			BatchSize:       100,
			WorkerCount:     2,
			TempDir:         tempDir,
			MaxErrorsStored: 50,
		},
	}

	mockService := &MockCSVImportService{}
	ctrl := NewCSVImportController(mockService, nil, cfg)

	t.Run("missing file returns 400", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		writer.Close()

		req := httptest.NewRequest("POST", "/api/v1/csv-imports", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		w := httptest.NewRecorder()

		ctrl.Upload(w, req)

		th.AssertResponseStatus(w, http.StatusBadRequest)
	})

	t.Run("non-csv file returns 400", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		part, _ := writer.CreateFormFile("file", "test.txt")
		part.Write([]byte("test content"))
		writer.Close()

		req := httptest.NewRequest("POST", "/api/v1/csv-imports", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		w := httptest.NewRecorder()

		ctrl.Upload(w, req)

		th.AssertResponseStatus(w, http.StatusBadRequest)
	})
}

func TestCSVImportController_GetStatus(t *testing.T) {
	th := NewTestHelper(t)

	cfg := &config.Config{
		CSVProcessing: config.CSVProcessing{
			MaxFileSizeMB:   10,
			BatchSize:       100,
			WorkerCount:     2,
			TempDir:         "/tmp/csv-imports-test",
			MaxErrorsStored: 50,
		},
	}

	t.Run("invalid uuid returns 400", func(t *testing.T) {
		mockService := &MockCSVImportService{}
		ctrl := NewCSVImportController(mockService, nil, cfg)

		req, w := th.CreateRequest("GET", "/api/v1/csv-imports/invalid-uuid", nil)
		req = th.SetupChiContext(req, map[string]string{"import_id": "invalid-uuid"})

		ctrl.GetStatus(w, req)

		th.AssertResponseStatus(w, http.StatusBadRequest)
	})

	t.Run("valid uuid returns 200", func(t *testing.T) {
		testID := uuid.Must(uuid.NewV4())

		mockService := &MockCSVImportService{
			getImportStatusFunc: func() (*dto.CSVImportStatusResponse, error) {
				return &dto.CSVImportStatusResponse{
					ID:            testID.String(),
					Filename:      "test.csv",
					Status:        "pending",
					ProcessedRows: 0,
					FailedRows:    0,
				}, nil
			},
		}

		ctrl := NewCSVImportController(mockService, nil, cfg)

		req, w := th.CreateRequest("GET", "/api/v1/csv-imports/"+testID.String(), nil)
		req = th.SetupChiContext(req, map[string]string{"import_id": testID.String()})

		ctrl.GetStatus(w, req)

		th.AssertResponseStatus(w, http.StatusOK)
		th.AssertJSONResponse(w, nil)
	})
}

func TestCSVImportController_ListImports(t *testing.T) {
	th := NewTestHelper(t)

	cfg := &config.Config{
		CSVProcessing: config.CSVProcessing{
			MaxFileSizeMB:   10,
			BatchSize:       100,
			WorkerCount:     2,
			TempDir:         "/tmp/csv-imports-test",
			MaxErrorsStored: 50,
		},
	}

	t.Run("list without pagination returns 200", func(t *testing.T) {
		mockService := &MockCSVImportService{
			listImportsFunc: func() (*dto.CSVImportListResponse, error) {
				return &dto.CSVImportListResponse{
					Imports: []dto.CSVImportStatusResponse{
						{
							ID:       uuid.Must(uuid.NewV4()).String(),
							Filename: "test1.csv",
							Status:   "completed",
						},
						{
							ID:       uuid.Must(uuid.NewV4()).String(),
							Filename: "test2.csv",
							Status:   "pending",
						},
					},
					Pagination: &dto.PaginationMetadata{
						Total:   2,
						Limit:   100,
						Offset:  0,
						HasMore: false,
					},
				}, nil
			},
		}

		ctrl := NewCSVImportController(mockService, nil, cfg)

		req, w := th.CreateRequest("GET", "/api/v1/csv-imports", nil)
		ctrl.ListImports(w, req)

		th.AssertResponseStatus(w, http.StatusOK)
		th.AssertJSONResponse(w, nil)
	})

	t.Run("list with pagination parameters returns 200", func(t *testing.T) {
		mockService := &MockCSVImportService{
			listImportsFunc: func() (*dto.CSVImportListResponse, error) {
				return &dto.CSVImportListResponse{
					Imports: []dto.CSVImportStatusResponse{},
					Pagination: &dto.PaginationMetadata{
						Total:   100,
						Limit:   10,
						Offset:  20,
						HasMore: true,
					},
				}, nil
			},
		}

		ctrl := NewCSVImportController(mockService, nil, cfg)

		req, w := th.CreateRequest("GET", "/api/v1/csv-imports?limit=10&offset=20", nil)
		ctrl.ListImports(w, req)

		th.AssertResponseStatus(w, http.StatusOK)
		th.AssertJSONResponse(w, nil)
	})
}

func TestCSVImportController_E2E_Upload(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	db := SetupTestDB(t)

	tempDir := "/tmp/csv-imports-e2e-test"
	os.MkdirAll(tempDir, 0755)
	defer os.RemoveAll(tempDir)

	testCSVPath := filepath.Join(tempDir, "test-upload.csv")
	csvContent := `user_id,segmentation_type,segmentation_name,data
1,specialty,Cardiologia,{"experience_years": 5}
2,city,São Paulo,{"region": "Southeast"}
3,drug,Aspirina,{"dosage": "100mg"}
`
	err := os.WriteFile(testCSVPath, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}
	defer os.Remove(testCSVPath)

	cfg := &config.Config{
		CSVProcessing: config.CSVProcessing{
			MaxFileSizeMB:   10,
			BatchSize:       100,
			WorkerCount:     2,
			TempDir:         tempDir,
			MaxErrorsStored: 50,
		},
	}

	mockService := &MockCSVImportService{}
	ctrl := NewCSVImportController(mockService, db, cfg)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	file, err := os.Open(testCSVPath)
	if err != nil {
		t.Fatalf("Failed to open test CSV: %v", err)
	}
	defer file.Close()

	part, err := writer.CreateFormFile("file", "test-upload.csv")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}

	_, err = io.Copy(part, file)
	if err != nil {
		t.Fatalf("Failed to copy file content: %v", err)
	}

	writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/csv-imports", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	ctrl.Upload(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("Expected status 202, got %d", w.Code)
		t.Logf("Response body: %s", w.Body.String())
	}
}
