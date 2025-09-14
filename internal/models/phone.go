package models

import "time"

type Phone struct {
	ID        int    `gorm:"primaryKey"`
	ContactID int    `gorm:"not null"`
	Phone     string `gorm:"size:20;unique;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
