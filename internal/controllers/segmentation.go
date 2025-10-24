package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"memed/helpers/adapter"
	"memed/internal/dto"
	"memed/internal/services"
)

type SegmentationController struct {
	service services.SegmentationService
}

func NewSegmentationController(service services.SegmentationService) *SegmentationController {
	return &SegmentationController{service: service}
}

func (c *SegmentationController) GetByUserID(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "user_id")

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		adapter.HTTPErrorResponse(w, http.StatusBadRequest, errors.New("user_id must be a valid integer"))
		return
	}

	if userID <= 0 {
		adapter.HTTPErrorResponse(w, http.StatusBadRequest, errors.New("user_id must be a positive integer"))
		return
	}

	pagination := c.parsePaginationParams(r)

	response, err := c.service.GetByUserID(r.Context(), userID, pagination)
	if err != nil {
		adapter.HTTPErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	adapter.HTTPResponseWithPayload(w, response, http.StatusOK)
}

func (c *SegmentationController) parsePaginationParams(r *http.Request) *dto.PaginationParams {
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

	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		params.Cursor = cursor
	}

	return params
}
