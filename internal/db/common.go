package db

import (
	"context"

	"gorm.io/gorm"

	"memed/helpers"
)

type DBCommonInterface interface {
	IsDBReady() bool
}

type DBCommon struct {
	db *gorm.DB
}

func NewDBCommon(db *gorm.DB) DBCommonInterface {
	return &DBCommon{db: db}
}

func (d *DBCommon) IsDBReady() bool {
	ctx, cancel := helpers.WithShortDBTimeout(context.Background())
	defer cancel()

	var count int64
	d.db.WithContext(ctx).Raw("SELECT 1").Scan(&count)
	return count > 0
}
