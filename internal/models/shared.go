package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
	"gorm.io/gorm"

	"memed/helpers/request"
)

type Shared struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
	RequestID string    `json:"-"`
}

func (m *Shared) BeforeCreate(tx *gorm.DB) (err error) {
	m.RequestID = request.GetReqID(tx.Statement.Context)
	return nil
}

func (m *Shared) BeforeUpdate(tx *gorm.DB) (err error) {
	m.RequestID = request.GetReqID(tx.Statement.Context)
	return nil
}
