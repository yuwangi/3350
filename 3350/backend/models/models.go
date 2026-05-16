package models

import (
	"time"

	"gorm.io/gorm"
)

type ExcelRecord struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	OriginalName string         `json:"original_name"`
	FileName     string         `json:"file_name"`
	Status       string         `json:"status"` // processing, completed, failed
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
