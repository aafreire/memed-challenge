package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"go.uber.org/mock/gomock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type TestHelper struct {
	t *testing.T
}

func NewTestHelper(t *testing.T) *TestHelper {
	return &TestHelper{t: t}
}

func (th *TestHelper) CreateRequest(method, path string, body interface{}) (*http.Request, *httptest.ResponseRecorder) {
	var jsonBody []byte
	var err error

	if body != nil {
		switch v := body.(type) {
		case []byte:
			jsonBody = v
		default:
			jsonBody, err = json.Marshal(body)
			if err != nil {
				th.t.Fatalf("Failed to marshal request body: %v", err)
			}
		}
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	return req, w
}

func (th *TestHelper) SetupChiContext(req *http.Request, params map[string]string) *http.Request {
	rctx := chi.NewRouteContext()
	for key, value := range params {
		rctx.URLParams.Add(key, value)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func (th *TestHelper) SetupChiContextWithEmail(req *http.Request, email string) *http.Request {
	params := make(map[string]string)
	if email != "" {
		params["email"] = email
	}
	return th.SetupChiContext(req, params)
}

func CreateMockController[T any](t *testing.T, service T) (*gomock.Controller, T) {
	ctrl := gomock.NewController(t)
	return ctrl, service
}

func (th *TestHelper) AssertResponseStatus(w *httptest.ResponseRecorder, expectedStatus int) {
	if w.Code != expectedStatus {
		th.t.Errorf("Expected status %d, got %d", expectedStatus, w.Code)
	}
}

func (th *TestHelper) AssertResponseBody(w *httptest.ResponseRecorder, expectedBody string) {
	if w.Body.String() != expectedBody {
		th.t.Errorf("Expected body %q, got %q", expectedBody, w.Body.String())
	}
}

func (th *TestHelper) AssertJSONResponse(w *httptest.ResponseRecorder, expectedStructure interface{}) {
	var response interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		th.t.Errorf("Response is not valid JSON: %v", err)
	}
}

func (th *TestHelper) CreateMalformedJSON() []byte {
	return []byte(`{"field": "value",}`)
}

func (th *TestHelper) CreateEmptyJSON() []byte {
	return []byte(`{}`)
}

type TestCase struct {
	Name           string
	Method         string
	Path           string
	Body           interface{}
	URLParams      map[string]string
	ExpectedStatus int
	ExpectedBody   string
	SetupMock      func()
}

func (th *TestHelper) RunTestCases(testCases []TestCase, handler func(http.ResponseWriter, *http.Request)) {
	for _, tc := range testCases {
		th.t.Run(tc.Name, func(t *testing.T) {
			req, w := th.CreateRequest(tc.Method, tc.Path, tc.Body)

			if tc.URLParams != nil {
				req = th.SetupChiContext(req, tc.URLParams)
			}

			if tc.SetupMock != nil {
				tc.SetupMock()
			}

			handler(w, req)

			th.AssertResponseStatus(w, tc.ExpectedStatus)
			if tc.ExpectedBody != "" {
				th.AssertResponseBody(w, tc.ExpectedBody)
			}
		})
	}
}

func SetupTestDB(t *testing.T) *gorm.DB {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL not set, skipping test that requires database")
	}

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	return db
}
