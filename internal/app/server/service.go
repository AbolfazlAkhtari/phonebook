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

	notUniqueErr := s.checkNumberUniqueness(ctx, input.Phones, 0)
	if notUniqueErr != nil {
		return nil, notUniqueErr
	}

	err := s.contactRepo.Create(ctx, &contact)
	if err != nil {
		return nil, err
	}

	output := mapContactToPhonebookOutput([]models.Contact{contact})

	return &output[0], nil
}

func (s Service) list(ctx context.Context, input ListPhonebook) ([]PhoneBookOutput, error) {
	contacts, err := s.contactRepo.List(ctx, input.Needle)
	if err != nil {
		return nil, err
	}

	output := mapContactToPhonebookOutput(contacts)

	return output, nil
}

func (s Service) update(ctx context.Context, input UpdatePhonebook) (*PhoneBookOutput, error) {
	contact := mapUpdatePhonebookToContact(input)

	notUniqueErr := s.checkNumberUniqueness(ctx, input.Phones, contact.ID)
	if notUniqueErr != nil {
		return nil, notUniqueErr
	}

	err := s.contactRepo.Update(ctx, &contact)
	if err != nil {
		return nil, err
	}

	output := mapContactToPhonebookOutput([]models.Contact{contact})

	return &output[0], nil
}

func (s Service) checkNumberUniqueness(ctx context.Context, phones []string, contactId int) error {
	numbers, err := s.phoneRepo.FindByNumbers(ctx, phones, contactId)
	if err != nil {
		return err
	}

	if len(numbers) > 0 {
		return PhoneNumberExistsErr
	}

	return nil
}
