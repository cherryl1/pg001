package model

import (
	"time"

	"gorm.io/gorm"
)

type Debt struct {
	gorm.Model
	DebtName string
	Amount   int64
	Date     time.Time
	UserID   uint
}
