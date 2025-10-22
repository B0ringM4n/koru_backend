package models

import (
	"time"

	"github.com/google/uuid"
)

type TransactionType uint

const (
	TransactionIncome  TransactionType = 1
	TransactionExpense TransactionType = 2
)

type TransactionCategory struct {
	ID        uint            `gorm:"primaryKey"`
	UserID    *uuid.UUID      `gorm:"type:uuid;index"`
	Name      string          `gorm:"size:120;not null"`
	Type      TransactionType `gorm:"size:30;not null"`
	CreatedAt time.Time
}
