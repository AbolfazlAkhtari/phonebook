package server

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"phonebook/internal/models"
	"phonebook/internal/pkg/phonebook"
	contactRepo "phonebook/internal/repositories/contact"
	phoneRepo "phonebook/internal/repositories/phone"
)

var PhoneNumberExistsErr = errors.New("phone number already exists")

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Service {
	return Service{
		db: db,
	}
}

func (s Service) create(ctx context.Context, input phonebook.StorePhonebook) (*phonebook.PhoneBookOutput, error) {
	contact := mapStorePhonebookToContact(input)

	notUniqueErr := s.checkNumberUniqueness(ctx, input.Phones, 0)
	if notUniqueErr != nil {
		return nil, notUniqueErr
	}

	err := contactRepo.Create(ctx, s.db, &contact)
	if err != nil {
		return nil, err
	}

	output := mapContactToPhonebookOutput([]models.Contact{contact})

	return &output[0], nil
}

func (s Service) list(ctx context.Context, input phonebook.ListPhonebook) ([]phonebook.PhoneBookOutput, error) {
	contacts, err := contactRepo.List(ctx, s.db, input.Needle)
	if err != nil {
		return nil, err
	}

	output := mapContactToPhonebookOutput(contacts)

	return output, nil
}

func (s Service) show(ctx context.Context, id int) (*phonebook.PhoneBookOutput, error) {
	contact, err := contactRepo.Show(ctx, s.db, id)
	if err != nil {
		return nil, err
	}

	output := mapContactToPhonebookOutput([]models.Contact{contact})

	return &output[0], nil
}

func (s Service) update(ctx context.Context, input phonebook.UpdatePhonebook) (*phonebook.PhoneBookOutput, error) {
	contact := mapUpdatePhonebookToContact(input)

	notUniqueErr := s.checkNumberUniqueness(ctx, input.Phones, contact.ID)
	if notUniqueErr != nil {
		return nil, notUniqueErr
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := contactRepo.FindAndLock(ctx, s.db, &contact)
		if err != nil {
			return err
		}

		err = contactRepo.Update(ctx, s.db, &contact)
		if err != nil {
			return err
		}

		var phones []string

		for _, p := range contact.Phones {
			err := phoneRepo.CreatePhoneIfNotExists(ctx, s.db, contact.ID, p.Phone)
			if err != nil {
				return err
			}
			phones = append(phones, p.Phone)
		}

		err = phoneRepo.SyncPhones(ctx, s.db, contact.ID, phones)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	output := mapContactToPhonebookOutput([]models.Contact{contact})

	return &output[0], nil
}

func (s Service) checkNumberUniqueness(ctx context.Context, phones []string, contactId int) error {
	numbers, err := phoneRepo.FindByNumbers(ctx, s.db, phones, contactId)
	if err != nil {
		return err
	}

	if len(numbers) > 0 {
		return PhoneNumberExistsErr
	}

	return nil
}
