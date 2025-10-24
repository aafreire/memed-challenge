package services

import (
	"context"
	"encoding/base64"
	"encoding/json"

	"gorm.io/gorm"

	"memed/internal/dto"
	"memed/internal/models"
)

type SegmentationService interface {
	GetByUserID(ctx context.Context, userID int, params *dto.PaginationParams) (*dto.SegmentationResponse, error)
}

type segmentationService struct {
	db *gorm.DB
}

func NewSegmentationService(db *gorm.DB) SegmentationService {
	return &segmentationService{db: db}
}

func (s *segmentationService) GetByUserID(ctx context.Context, userID int, params *dto.PaginationParams) (*dto.SegmentationResponse, error) {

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
	if err := s.db.WithContext(ctx).
		Model(&models.Segmentation{}).
		Where("user_id = ?", userID).
		Count(&total).Error; err != nil {
		return nil, err
	}

	query := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("segmentation_type, segmentation_name, id")

	if params.Cursor != "" {

		cursorID, err := decodeCursor(params.Cursor)
		if err == nil {
			query = query.Where("id > ?", cursorID)
		}

	} else if params.Offset > 0 {

		query = query.Offset(params.Offset)
	}

	query = query.Limit(params.Limit + 1)

	var segmentations []models.Segmentation
	if err := query.Find(&segmentations).Error; err != nil {
		return nil, err
	}

	hasMore := len(segmentations) > params.Limit
	var nextCursor *string
	if hasMore {

		segmentations = segmentations[:params.Limit]

		lastID := segmentations[len(segmentations)-1].ID.String()
		cursor := encodeCursor(lastID)
		nextCursor = &cursor
	}

	grouped := make(map[string][]dto.SegmentationItem)

	for _, seg := range segmentations {

		var data map[string]interface{}
		if err := json.Unmarshal(seg.Data, &data); err != nil {

			data = make(map[string]interface{})
		}

		item := dto.SegmentationItem{
			Name: seg.SegmentationName,
			Data: data,
		}

		typeKey := pluralize(seg.SegmentationType)

		grouped[typeKey] = append(grouped[typeKey], item)
	}

	pagination := &dto.PaginationMetadata{
		Total:      int(total),
		Limit:      params.Limit,
		HasMore:    hasMore,
		NextCursor: nextCursor,
	}

	if params.Cursor == "" {
		pagination.Offset = params.Offset
	}

	response := &dto.SegmentationResponse{
		UserID:        userID,
		Segmentations: grouped,
		Pagination:    pagination,
	}

	return response, nil
}

func pluralize(word string) string {

	length := len(word)

	if length == 0 {
		return word
	}

	if word[length-1] == 's' {
		return word
	}

	if length > 1 && word[length-1] == 'y' {
		prevChar := word[length-2]
		if !isVowel(prevChar) {
			return word[:length-1] + "ies"
		}
	}

	if length > 1 {
		lastTwo := word[length-2:]
		if lastTwo == "ch" || lastTwo == "sh" {
			return word + "es"
		}
	}
	if word[length-1] == 'x' || word[length-1] == 's' || word[length-1] == 'z' {
		return word + "es"
	}

	return word + "s"
}

func isVowel(c byte) bool {
	return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' ||
		c == 'A' || c == 'E' || c == 'I' || c == 'O' || c == 'U'
}

func encodeCursor(id string) string {
	return base64.StdEncoding.EncodeToString([]byte(id))
}

func decodeCursor(cursor string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}
