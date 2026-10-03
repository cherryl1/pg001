package model

import (
	"time"

	"gorm.io/gorm"
)

type Bill struct {
	gorm.Model
	BillName string
	Date     time.Time
	Income   int64
	Outcome  int64
	AbID     uint
}
