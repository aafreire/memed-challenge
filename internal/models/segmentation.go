package models

import (
	"gorm.io/datatypes"
)

type Segmentation struct {
	Shared
	UserID           int            `json:"user_id" gorm:"not null;index:idx_segmentations_user_id;index:idx_segmentations_user_type"`
	SegmentationType string         `json:"segmentation_type" gorm:"size:100;not null;index:idx_segmentations_type;index:idx_segmentations_user_type"`
	SegmentationName string         `json:"segmentation_name" gorm:"size:255;not null"`
	Data             datatypes.JSON `json:"data" gorm:"type:jsonb;not null"`
}

func (Segmentation) TableName() string {
	return "segmentations"
}
