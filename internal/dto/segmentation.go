package dto

type SegmentationResponse struct {
	UserID        int                            `json:"user_id"`
	Segmentations map[string][]SegmentationItem  `json:"segmentations"`
	Pagination    *PaginationMetadata            `json:"pagination,omitempty"`
}

type SegmentationItem struct {
	Name string                 `json:"name"`
	Data map[string]interface{} `json:"data"`
}

type PaginationParams struct {
	Limit  int
	Offset int
	Cursor string
}

type PaginationMetadata struct {
	Total      int     `json:"total"`
	Limit      int     `json:"limit"`
	Offset     int     `json:"offset,omitempty"`
	NextCursor *string `json:"next_cursor,omitempty"`
	HasMore    bool    `json:"has_more"`
}
