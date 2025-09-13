package server

import (
	"phonebook/internal/models"
)

func mapStorePhonebookToContact(input StorePhonebook) models.Contact {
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

func mapUpdatePhonebookToContact(input UpdatePhonebook) models.Contact {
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

func mapContactToPhonebookOutput(contacts []models.Contact) (output []PhoneBookOutput) {
	for _, contact := range contacts {
		var phones []string

		for _, phone := range contact.Phones {
			phones = append(phones, phone.Phone)
		}

		output = append(output, PhoneBookOutput{
			Firstname: contact.Firstname,
			Lastname:  contact.Lastname,
			Phones:    phones,
		})
	}

	return output
}
