package task

import "gorm.io/gorm"

type Task struct {
	gorm.Model
	Title     string `json:"title" gorm:"type:varchar(255);not null"`
	Completed bool   `json:"completed" gorm:"default:false"`
}
