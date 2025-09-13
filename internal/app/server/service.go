package server

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"phonebook/internal/models"
	contactRepo "phonebook/internal/repositories/contact"
	"phonebook/internal/repositories/phone"
)

var PhoneNumberExistsErr = errors.New("phone number already exists")

type Service struct {
	db          *gorm.DB
	contactRepo contactRepo.Repository
	phoneRepo   phone.Repository
}

func NewService(db *gorm.DB) Service {
	return Service{
		db:          db,
		contactRepo: contactRepo.NewRepository(db),
		phoneRepo:   phone.NewRepository(db),
	}
}

func (s Service) create(ctx context.Context, input StorePhonebook) (*PhoneBookOutput, error) {
	contact := mapStorePhonebookToContact(input)

	numbers, err := s.phoneRepo.FindByNumbers(ctx, input.Phones)
	if err != nil {
		return nil, err
	}

	if len(numbers) > 0 {
		return nil, PhoneNumberExistsErr
	}

	err = s.contactRepo.Create(ctx, &contact)
	if err != nil {
		return nil, err
	}

	output := mapContactToPhonebookOutput([]models.Contact{contact})

	return &output[0], nil
}
