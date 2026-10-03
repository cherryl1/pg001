package model

import "gorm.io/gorm"

type Ab struct {
	gorm.Model
	Name   string
	UserID uint
	Bills  []Bill
}
