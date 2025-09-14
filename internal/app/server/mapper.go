package server

import (
	"phonebook/internal/models"
	"phonebook/internal/pkg/phonebook"
)

func mapStorePhonebookToContact(input phonebook.StorePhonebook) models.Contact {
	var phones []models.Phone

	for _, phoneInput := range input.Phones {
		phones = append(phones, models.Phone{
			Phone: phoneInput,
		})
	}

	return models.Contact{
		Firstname: input.Firstname,
		Lastname:  input.Lastname,
		Phones:    phones,
	}
}

func mapUpdatePhonebookToContact(input phonebook.UpdatePhonebook) models.Contact {
	var phones []models.Phone

	for _, phoneInput := range input.Phones {
		phones = append(phones, models.Phone{
			Phone: phoneInput,
		})
	}

	return models.Contact{
		ID:        input.ContactID,
		Firstname: input.Firstname,
		Lastname:  input.Lastname,
		Phones:    phones,
	}
}

func mapContactToPhonebookOutput(contacts []models.Contact) (output []phonebook.PhoneBookOutput) {
	for _, contact := range contacts {
		var phones []string

		for _, phone := range contact.Phones {
			phones = append(phones, phone.Phone)
		}

		output = append(output, phonebook.PhoneBookOutput{
			ID:        contact.ID,
			Firstname: contact.Firstname,
			Lastname:  contact.Lastname,
			Phones:    phones,
		})
	}

	return output
}
