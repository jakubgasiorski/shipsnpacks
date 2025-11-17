package models

import "time"

type PackSize struct {
	ID        uint      `gorm:"primaryKey"`
	Label     string    `gorm:"size:120;not null"`
	Size      int       `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

