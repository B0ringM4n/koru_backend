package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Budget struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID     uuid.UUID `gorm:"type:uuid;index;not null"`
	CategoryID uint      `gorm:"index;not null"`
	TargetDate time.Time `gorm:"index;not null"`
	Goal       int64     `gorm:"not null"`
	Currency   string    `gorm:"size:3;not null;default:MXN"`
	CreatedAt  time.Time
}

func (b *Budget) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return
}
