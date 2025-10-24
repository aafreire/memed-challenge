package controllers

import (
	"errors"
	"net/http"

	"memed/helpers/adapter"
	"memed/internal/db"
)

type HealthController struct {
	db db.DBCommonInterface
}

func NewHealthController(db db.DBCommonInterface) *HealthController {
	return &HealthController{db: db}
}

func (hc *HealthController) Index(w http.ResponseWriter, r *http.Request) {
	if !hc.db.IsDBReady() {
		adapter.HTTPErrorResponse(w, http.StatusServiceUnavailable, errors.New("db is not ready"))
		return
	}

	adapter.HTTPResponseWithPayload(w, map[string]interface{}{
		"status": "healthy",
	}, http.StatusOK)
}
