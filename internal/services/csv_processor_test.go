package services

import (
	"strconv"
	"testing"
)

func TestValidateHeader(t *testing.T) {
	processor := &CSVProcessor{}

	tests := []struct {
		name        string
		header      []string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid header",
			header:      []string{"user_id", "segmentation_type", "segmentation_name", "data"},
			expectError: false,
		},
		{
			name:        "missing column",
			header:      []string{"user_id", "segmentation_type", "segmentation_name"},
			expectError: true,
			errorMsg:    "expected 4 columns, got 3",
		},
		{
			name:        "extra column",
			header:      []string{"user_id", "segmentation_type", "segmentation_name", "data", "extra"},
			expectError: true,
			errorMsg:    "expected 4 columns, got 5",
		},
		{
			name:        "wrong column name",
			header:      []string{"user_id", "type", "segmentation_name", "data"},
			expectError: true,
			errorMsg:    "column 1: expected \"segmentation_type\", got \"type\"",
		},
		{
			name:        "wrong order",
			header:      []string{"segmentation_type", "user_id", "segmentation_name", "data"},
			expectError: true,
			errorMsg:    "column 0: expected \"user_id\", got \"segmentation_type\"",
		},
		{
			name:        "empty header",
			header:      []string{},
			expectError: true,
			errorMsg:    "expected 4 columns, got 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := processor.validateHeader(tt.header)

			if tt.expectError {
				if err == nil {
					t.Errorf("validateHeader() expected error, got nil")
				} else if tt.errorMsg != "" && err.Error() != tt.errorMsg {
					t.Errorf("validateHeader() error = %q, want %q", err.Error(), tt.errorMsg)
				}
			} else {
				if err != nil {
					t.Errorf("validateHeader() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestValidateRow(t *testing.T) {
	processor := &CSVProcessor{}

	tests := []struct {
		name        string
		row         CSVRow
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid row",
			row: CSVRow{
				RowNumber:        1,
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             `{"experience_years": 5}`,
			},
			expectError: false,
		},
		{
			name: "valid row with complex JSON",
			row: CSVRow{
				RowNumber:        2,
				UserID:           "456",
				SegmentationType: "city",
				SegmentationName: "São Paulo",
				Data:             `{"region": "Southeast", "population": 12000000, "active": true}`,
			},
			expectError: false,
		},
		{
			name: "invalid user_id - not a number",
			row: CSVRow{
				RowNumber:        3,
				UserID:           "abc",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             `{"experience_years": 5}`,
			},
			expectError: true,
			errorMsg:    "user_id must be a positive integer",
		},
		{
			name: "invalid user_id - zero",
			row: CSVRow{
				RowNumber:        4,
				UserID:           "0",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             `{"experience_years": 5}`,
			},
			expectError: true,
			errorMsg:    "user_id must be a positive integer",
		},
		{
			name: "invalid user_id - negative",
			row: CSVRow{
				RowNumber:        5,
				UserID:           "-123",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             `{"experience_years": 5}`,
			},
			expectError: true,
			errorMsg:    "user_id must be a positive integer",
		},
		{
			name: "invalid segmentation_type - empty",
			row: CSVRow{
				RowNumber:        6,
				UserID:           "123",
				SegmentationType: "",
				SegmentationName: "Cardiologia",
				Data:             `{"experience_years": 5}`,
			},
			expectError: true,
			errorMsg:    "segmentation_type must be 1-100 characters",
		},
		{
			name: "invalid segmentation_type - too long",
			row: CSVRow{
				RowNumber:        7,
				UserID:           "123",
				SegmentationType: string(make([]byte, 101)),
				SegmentationName: "Cardiologia",
				Data:             `{"experience_years": 5}`,
			},
			expectError: true,
			errorMsg:    "segmentation_type must be 1-100 characters",
		},
		{
			name: "invalid segmentation_name - empty",
			row: CSVRow{
				RowNumber:        8,
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "",
				Data:             `{"experience_years": 5}`,
			},
			expectError: true,
			errorMsg:    "segmentation_name must be 1-255 characters",
		},
		{
			name: "invalid segmentation_name - too long",
			row: CSVRow{
				RowNumber:        9,
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: string(make([]byte, 256)),
				Data:             `{"experience_years": 5}`,
			},
			expectError: true,
			errorMsg:    "segmentation_name must be 1-255 characters",
		},
		{
			name: "invalid data - not JSON",
			row: CSVRow{
				RowNumber:        10,
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             "not a json",
			},
			expectError: true,
			errorMsg:    "data must be valid JSON",
		},
		{
			name: "invalid data - malformed JSON",
			row: CSVRow{
				RowNumber:        11,
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             `{"key": "value"`,
			},
			expectError: true,
			errorMsg:    "data must be valid JSON",
		},
		{
			name: "invalid data - empty string",
			row: CSVRow{
				RowNumber:        12,
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             "",
			},
			expectError: true,
			errorMsg:    "data must be valid JSON",
		},
		{
			name: "valid data - empty JSON object",
			row: CSVRow{
				RowNumber:        13,
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             `{}`,
			},
			expectError: false,
		},
		{
			name: "valid data - JSON with special characters",
			row: CSVRow{
				RowNumber:        14,
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "Cardiologia",
				Data:             `{"name": "São Paulo", "description": "Test with accents: á é í ó ú"}`,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seg, err := processor.validateRow(tt.row)

			if tt.expectError {
				if err == nil {
					t.Errorf("validateRow() expected error, got nil")
				} else if tt.errorMsg != "" && err.Error()[:len(tt.errorMsg)] != tt.errorMsg {
					t.Errorf("validateRow() error = %q, want to start with %q", err.Error(), tt.errorMsg)
				}
				if seg != nil {
					t.Errorf("validateRow() expected nil segmentation, got %+v", seg)
				}
			} else {
				if err != nil {
					t.Errorf("validateRow() unexpected error: %v", err)
				}
				if seg == nil {
					t.Error("validateRow() expected non-nil segmentation, got nil")
				} else {
					// Validate returned segmentation
					expectedUserID, _ := strconv.Atoi(tt.row.UserID)
					if seg.UserID != expectedUserID {
						t.Errorf("validateRow() UserID = %d, want %d", seg.UserID, expectedUserID)
					}
					if seg.SegmentationType != tt.row.SegmentationType {
						t.Errorf("validateRow() SegmentationType = %q, want %q", seg.SegmentationType, tt.row.SegmentationType)
					}
					if seg.SegmentationName != tt.row.SegmentationName {
						t.Errorf("validateRow() SegmentationName = %q, want %q", seg.SegmentationName, tt.row.SegmentationName)
					}
					if string(seg.Data) != tt.row.Data {
						t.Errorf("validateRow() Data = %q, want %q", string(seg.Data), tt.row.Data)
					}
				}
			}
		})
	}
}

func TestCSVProcessorConfig_Defaults(t *testing.T) {
	tests := []struct {
		name           string
		inputConfig    CSVProcessorConfig
		expectedConfig CSVProcessorConfig
	}{
		{
			name:        "all zero values",
			inputConfig: CSVProcessorConfig{},
			expectedConfig: CSVProcessorConfig{
				BatchSize:       1000,
				WorkerCount:     4,
				MaxErrorsStored: 100,
			},
		},
		{
			name: "negative values",
			inputConfig: CSVProcessorConfig{
				BatchSize:       -100,
				WorkerCount:     -2,
				MaxErrorsStored: -50,
			},
			expectedConfig: CSVProcessorConfig{
				BatchSize:       1000,
				WorkerCount:     4,
				MaxErrorsStored: 100,
			},
		},
		{
			name: "partial config",
			inputConfig: CSVProcessorConfig{
				BatchSize:   2000,
				WorkerCount: 0,
			},
			expectedConfig: CSVProcessorConfig{
				BatchSize:       2000,
				WorkerCount:     4,
				MaxErrorsStored: 100,
			},
		},
		{
			name: "custom values",
			inputConfig: CSVProcessorConfig{
				BatchSize:       5000,
				WorkerCount:     8,
				MaxErrorsStored: 200,
			},
			expectedConfig: CSVProcessorConfig{
				BatchSize:       5000,
				WorkerCount:     8,
				MaxErrorsStored: 200,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processor := NewCSVProcessor(nil, tt.inputConfig)

			if processor.config.BatchSize != tt.expectedConfig.BatchSize {
				t.Errorf("BatchSize = %d, want %d", processor.config.BatchSize, tt.expectedConfig.BatchSize)
			}
			if processor.config.WorkerCount != tt.expectedConfig.WorkerCount {
				t.Errorf("WorkerCount = %d, want %d", processor.config.WorkerCount, tt.expectedConfig.WorkerCount)
			}
			if processor.config.MaxErrorsStored != tt.expectedConfig.MaxErrorsStored {
				t.Errorf("MaxErrorsStored = %d, want %d", processor.config.MaxErrorsStored, tt.expectedConfig.MaxErrorsStored)
			}
		})
	}
}

func TestValidateRow_EdgeCases(t *testing.T) {
	processor := &CSVProcessor{}

	tests := []struct {
		name        string
		row         CSVRow
		expectError bool
		description string
	}{
		{
			name: "max valid user_id",
			row: CSVRow{
				UserID:           "2147483647",
				SegmentationType: "specialty",
				SegmentationName: "Test",
				Data:             `{}`,
			},
			expectError: false,
			description: "Should accept maximum valid integer",
		},
		{
			name: "segmentation_type - exactly 100 chars",
			row: CSVRow{
				UserID:           "123",
				SegmentationType: string(make([]byte, 100)),
				SegmentationName: "Test",
				Data:             `{}`,
			},
			expectError: false,
			description: "Should accept exactly 100 characters",
		},
		{
			name: "segmentation_name - exactly 255 chars",
			row: CSVRow{
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: string(make([]byte, 255)),
				Data:             `{}`,
			},
			expectError: false,
			description: "Should accept exactly 255 characters",
		},
		{
			name: "data - nested JSON",
			row: CSVRow{
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "Test",
				Data:             `{"level1": {"level2": {"level3": "value"}}}`,
			},
			expectError: false,
			description: "Should accept nested JSON",
		},
		{
			name: "data - array in JSON",
			row: CSVRow{
				UserID:           "123",
				SegmentationType: "specialty",
				SegmentationName: "Test",
				Data:             `{"items": [1, 2, 3], "names": ["a", "b", "c"]}`,
			},
			expectError: false,
			description: "Should accept arrays in JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := processor.validateRow(tt.row)

			if tt.expectError && err == nil {
				t.Errorf("%s: expected error, got nil", tt.description)
			}
			if !tt.expectError && err != nil {
				t.Errorf("%s: unexpected error: %v", tt.description, err)
			}
		})
	}
}
