package models

import "time"

type Contact struct {
	ID        int     `gorm:"primaryKey"`
	Firstname string  `gorm:"size:50;not null"`
	Lastname  string  `gorm:"size:50;not null"`
	Phones    []Phone `gorm:"foreignKey:ContactID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
