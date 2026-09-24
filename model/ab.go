package model

import "gorm.io/gorm"

type Ab struct {
	gorm.Model
	Name   string
	BillID uint
}
