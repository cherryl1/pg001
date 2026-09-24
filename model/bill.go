package model

import (
	"time"

	"gorm.io/gorm"
)

type Bill struct {
	gorm.Model
	BillName string
	Date     time.Time
	Income   float32
	Outcome  float32
}
