package services

import (
	"strings"
	"testing"
)

func TestPluralize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "drug to drugs",
			input:    "drug",
			expected: "drugs",
		},
		{
			name:     "patient to patients",
			input:    "patient",
			expected: "patients",
		},
		{
			name:     "doctor to doctors",
			input:    "doctor",
			expected: "doctors",
		},

		{
			name:     "specialty to specialties",
			input:    "specialty",
			expected: "specialties",
		},
		{
			name:     "city to cities",
			input:    "city",
			expected: "cities",
		},
		{
			name:     "category to categories",
			input:    "category",
			expected: "categories",
		},
		{
			name:     "country to countries",
			input:    "country",
			expected: "countries",
		},

		{
			name:     "day to days",
			input:    "day",
			expected: "days",
		},
		{
			name:     "boy to boys",
			input:    "boy",
			expected: "boys",
		},
		{
			name:     "key to keys",
			input:    "key",
			expected: "keys",
		},

		{
			name:     "batch to batches",
			input:    "batch",
			expected: "batches",
		},
		{
			name:     "church to churches",
			input:    "church",
			expected: "churches",
		},
		{
			name:     "dish to dishes",
			input:    "dish",
			expected: "dishes",
		},
		{
			name:     "box to boxes",
			input:    "box",
			expected: "boxes",
		},
		{
			name:     "buzz to buzzes",
			input:    "buzz",
			expected: "buzzes",
		},

		{
			name:     "drugs stays drugs",
			input:    "drugs",
			expected: "drugs",
		},
		{
			name:     "doctors stays doctors",
			input:    "doctors",
			expected: "doctors",
		},
		{
			name:     "cities stays cities",
			input:    "cities",
			expected: "cities",
		},

		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "single character a",
			input:    "a",
			expected: "as",
		},
		{
			name:     "single character y",
			input:    "y",
			expected: "ys",
		},
		{
			name:     "single character s",
			input:    "s",
			expected: "s",
		},

		{
			name:     "region to regions",
			input:    "region",
			expected: "regions",
		},
		{
			name:     "diagnosis stays diagnosis (already ends with s)",
			input:    "diagnosis",
			expected: "diagnosis",
		},
		{
			name:     "pharmacy to pharmacies",
			input:    "pharmacy",
			expected: "pharmacies",
		},

		{
			name:     "City with capital C",
			input:    "City",
			expected: "Cities",
		},
		{
			name:     "Drug with capital D",
			input:    "Drug",
			expected: "Drugs",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pluralize(tt.input)
			if result != tt.expected {
				t.Errorf("pluralize(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsVowel(t *testing.T) {
	tests := []struct {
		name     string
		input    byte
		expected bool
	}{
		{"a is vowel", 'a', true},
		{"e is vowel", 'e', true},
		{"i is vowel", 'i', true},
		{"o is vowel", 'o', true},
		{"u is vowel", 'u', true},

		{"A is vowel", 'A', true},
		{"E is vowel", 'E', true},
		{"I is vowel", 'I', true},
		{"O is vowel", 'O', true},
		{"U is vowel", 'U', true},

		{"b is not vowel", 'b', false},
		{"c is not vowel", 'c', false},
		{"d is not vowel", 'd', false},
		{"t is not vowel", 't', false},
		{"y is not vowel", 'y', false},
		{"z is not vowel", 'z', false},

		{"B is not vowel", 'B', false},
		{"C is not vowel", 'C', false},
		{"Z is not vowel", 'Z', false},

		{"space is not vowel", ' ', false},
		{"number is not vowel", '1', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isVowel(tt.input)
			if result != tt.expected {
				t.Errorf("isVowel(%c) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestEncodeCursor(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "encode UUID",
			input:    "550e8400-e29b-41d4-a716-446655440000",
			expected: "NTUwZTg0MDAtZTI5Yi00MWQ0LWE3MTYtNDQ2NjU1NDQwMDAw",
		},
		{
			name:     "encode simple string",
			input:    "test123",
			expected: "dGVzdDEyMw==",
		},
		{
			name:     "encode empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "encode string with special chars",
			input:    "abc-123_xyz",
			expected: "YWJjLTEyM194eXo=",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := encodeCursor(tt.input)
			if result != tt.expected {
				t.Errorf("encodeCursor(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDecodeCursor(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    string
		expectError bool
	}{
		{
			name:        "decode valid base64",
			input:       "NTUwZTg0MDAtZTI5Yi00MWQ0LWE3MTYtNDQ2NjU1NDQwMDAw",
			expected:    "550e8400-e29b-41d4-a716-446655440000",
			expectError: false,
		},
		{
			name:        "decode simple string",
			input:       "dGVzdDEyMw==",
			expected:    "test123",
			expectError: false,
		},
		{
			name:        "decode empty string",
			input:       "",
			expected:    "",
			expectError: false,
		},
		{
			name:        "decode invalid base64",
			input:       "not-valid-base64!!!",
			expected:    "",
			expectError: true,
		},
		{
			name:        "decode string with special chars",
			input:       "YWJjLTEyM194eXo=",
			expected:    "abc-123_xyz",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := decodeCursor(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("decodeCursor(%q) expected error, got nil", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("decodeCursor(%q) unexpected error: %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("decodeCursor(%q) = %q, want %q", tt.input, result, tt.expected)
				}
			}
		})
	}
}

func TestEncodeDecodeCursorRoundTrip(t *testing.T) {
	testCases := []string{
		"550e8400-e29b-41d4-a716-446655440000",
		"test-id-123",
		"abc123",
		"",
		"special-chars_with.dots",
	}

	for _, original := range testCases {
		t.Run("round trip: "+original, func(t *testing.T) {
			encoded := encodeCursor(original)
			decoded, err := decodeCursor(encoded)

			if err != nil {
				t.Errorf("decodeCursor failed for %q: %v", encoded, err)
			}

			if decoded != original {
				t.Errorf("round trip failed: original=%q, decoded=%q", original, decoded)
			}
		})
	}
}

func TestEncodeCursorIsBase64(t *testing.T) {
	input := "550e8400-e29b-41d4-a716-446655440000"
	encoded := encodeCursor(input)

	validChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="
	for _, char := range encoded {
		if !strings.ContainsRune(validChars, char) {
			t.Errorf("encodeCursor produced invalid base64 character: %c", char)
		}
	}
}
