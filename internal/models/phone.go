package models

import "time"

type Phone struct {
	ID        uint   `gorm:"primaryKey"`
	ContactID uint   `gorm:"not null"`
	Phone     string `gorm:"size:20;unique;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
