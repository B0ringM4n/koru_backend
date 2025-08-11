package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccountType string

const (
	AccountDebit      AccountType = "debit"
	AccountCredit     AccountType = "credit"
	AccountCash       AccountType = "cash"
	AccountSaving     AccountType = "saving"
	AccountInvestment AccountType = "investment"
)

type Account struct {
	ID        uuid.UUID   `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID   `gorm:"type:uuid;index;not null"`
	Name      string      `gorm:"size:120;not null"`
	Type      AccountType `gorm:"size:30;not null"`
	Currency  string      `gorm:"size:3;not null;default:MXN"`
	Balance   int64       `gorm:"not null;default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (a *Account) BeforeCreate(tx *gorm.DB) (err error) {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return
}
