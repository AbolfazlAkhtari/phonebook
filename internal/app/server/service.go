package server

import (
	"gorm.io/gorm"
	"phonebook/internal/repositories/contact"
)

type Service struct {
	db   *gorm.DB
	repo contact.Repository
}

func NewService(db *gorm.DB) Service {
	return Service{
		db:   db,
		repo: contact.NewRepository(db),
	}
}
