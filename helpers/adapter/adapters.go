package adapter

import (
	"encoding/json"
	"net/http"

	"github.com/asaskevich/govalidator"
)

type SuccessResponse struct {
	HTTPStatusCode int         `json:"-"`
	Data           interface{} `json:"data,omitempty"`
	Message        string      `json:"message,omitempty"`
}

type ErrorResponse struct {
	HTTPStatusCode int    `json:"-"`
	Code           int64  `json:"code,omitempty"`
	Status         string `json:"status,omitempty"`
	Error          string `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func NewErrorResponse(status int, err error) *ErrorResponse {
	return &ErrorResponse{
		HTTPStatusCode: status,
		Status:         http.StatusText(status),
		Error:          err.Error(),
	}
}

func NewSuccessResponse(status int, data interface{}, message string) *SuccessResponse {
	return &SuccessResponse{
		HTTPStatusCode: status,
		Data:           data,
		Message:        message,
	}
}

func HTTPErrorResponse(w http.ResponseWriter, httpCode int, err error) {
	resp := NewErrorResponse(httpCode, err)
	writeJSON(w, httpCode, resp)
}

func HTTPResponse(w http.ResponseWriter, httpCode int) {
	if httpCode == http.StatusNoContent {
		w.WriteHeader(httpCode)
		return
	}
	resp := NewSuccessResponse(httpCode, nil, http.StatusText(httpCode))
	writeJSON(w, httpCode, resp)
}

func HTTPResponseWithPayload(w http.ResponseWriter, payload interface{}, httpCode int) {
	resp := NewSuccessResponse(httpCode, payload, http.StatusText(httpCode))
	writeJSON(w, httpCode, resp)
}

func ValidateRequest(r *http.Request, v interface{}) error {
	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return err
	}

	if _, err := govalidator.ValidateStruct(v); err != nil {
		return err
	}

	return nil
}
