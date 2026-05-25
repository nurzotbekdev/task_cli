package models

import "gorm.io/gorm"

type Task struct {
	gorm.Model
	Title    string `gorm:"size:255;not null"`
	Status   string `gorm:"size:50;default:pending"`
	Priority string `gorm:"size:30;default:medium"`
}
