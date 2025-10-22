package models

import (
	"time"

	"gorm.io/gorm"
)

type AccountTypeEnum uint8

const (
	AccountDebit      AccountTypeEnum = 0
	AccountCredit     AccountTypeEnum = 1
	AccountCash       AccountTypeEnum = 2
	AccountSaving     AccountTypeEnum = 3
	AccountInvestment AccountTypeEnum = 4
)

type AccountType struct {
	ID          uint   `gorm:"primaryKey;autoIncrement"`
	Name        string `gorm:"size:120;not null"`
	Description string `gorm:"size:250;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}
