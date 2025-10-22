package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Transaction struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;index;not null"`
	AccountID   uuid.UUID `gorm:"type:uuid;index;not null"`
	CategoryID  *uint     `gorm:"index"`
	TypeId      uint      `gorm:"index;not null"`
	Amount      int64     `gorm:"not null"`
	Description string    `gorm:"size:500"`
	Currency    string    `gorm:"size:3;not null;default:MXN"`
	OccurredAt  time.Time `gorm:"index;not null"`
	Note        string    `gorm:"size:500"`
	CreatedAt   time.Time
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return
}
