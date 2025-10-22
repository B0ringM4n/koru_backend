package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email         string    `gorm:"uniqueIndex;size:320;not null"`
	Password      string    `gorm:"not null"`
	UserName      string    `gorm:"size:120"`
	FirstName     string    `gorm:"size:120"`
	LastName      string    `gorm:"size:120"`
	FirebaseToken *string   `gorm:"size:255;null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return
}
