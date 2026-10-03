package model

import (
	"time"

	"gorm.io/gorm"
)

type Asset struct {
	gorm.Model
	Name   string
	Amount int64
	Date   time.Time
	UserID uint
}
