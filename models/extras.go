package models

import (
	"time"

	"gorm.io/gorm"
)

type Attachment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	TaskID    uint           `gorm:"not null" json:"task_id"`
	FileName  string         `gorm:"not null" json:"file_name"`
	FileURL   string         `gorm:"not null" json:"file_url"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type ActivityLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TaskID    uint      `gorm:"not null" json:"task_id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	Action    string    `gorm:"not null" json:"action"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}
