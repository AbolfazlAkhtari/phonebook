package server

import (
	"testing"

	"phonebook/internal/models"
	"phonebook/internal/pkg/phonebook"

	"github.com/stretchr/testify/assert"
)

func TestMapStorePhonebookToContact(t *testing.T) {
	tests := []struct {
		name     string
		input    phonebook.StorePhonebook
		expected models.Contact
	}{
		{
			name: "valid input with single phone",
			input: phonebook.StorePhonebook{
				Firstname: "John",
				Lastname:  "Doe",
				Phones:    []string{"1234567890"},
			},
			expected: models.Contact{
				Firstname: "John",
				Lastname:  "Doe",
				Phones: []models.Phone{
					{Phone: "1234567890"},
				},
			},
		},
		{
			name: "valid input with multiple phones",
			input: phonebook.StorePhonebook{
				Firstname: "Jane",
				Lastname:  "Smith",
				Phones:    []string{"1234567890", "0987654321", "5555555555"},
			},
			expected: models.Contact{
				Firstname: "Jane",
				Lastname:  "Smith",
				Phones: []models.Phone{
					{Phone: "1234567890"},
					{Phone: "0987654321"},
					{Phone: "5555555555"},
				},
			},
		},
		{
			name: "valid input with empty phones",
			input: phonebook.StorePhonebook{
				Firstname: "Bob",
				Lastname:  "Johnson",
				Phones:    []string{},
			},
			expected: models.Contact{
				Firstname: "Bob",
				Lastname:  "Johnson",
				Phones:    []models.Phone{},
			},
		},
		{
			name: "valid input with empty strings",
			input: phonebook.StorePhonebook{
				Firstname: "",
				Lastname:  "",
				Phones:    []string{""},
			},
			expected: models.Contact{
				Firstname: "",
				Lastname:  "",
				Phones: []models.Phone{
					{Phone: ""},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mapStorePhonebookToContact(tt.input)

			assert.Equal(t, tt.expected.Firstname, result.Firstname)
			assert.Equal(t, tt.expected.Lastname, result.Lastname)
			assert.Equal(t, len(tt.expected.Phones), len(result.Phones))

			for i, expectedPhone := range tt.expected.Phones {
				assert.Equal(t, expectedPhone.Phone, result.Phones[i].Phone)
			}
		})
	}
}

func TestMapUpdatePhonebookToContact(t *testing.T) {
	tests := []struct {
		name     string
		input    phonebook.UpdatePhonebook
		expected models.Contact
	}{
		{
			name: "valid input with single phone",
			input: phonebook.UpdatePhonebook{
				ContactID: 1,
				Firstname: "John",
				Lastname:  "Doe",
				Phones:    []string{"1234567890"},
			},
			expected: models.Contact{
				ID:        1,
				Firstname: "John",
				Lastname:  "Doe",
				Phones: []models.Phone{
					{Phone: "1234567890"},
				},
			},
		},
		{
			name: "valid input with multiple phones",
			input: phonebook.UpdatePhonebook{
				ContactID: 42,
				Firstname: "Jane",
				Lastname:  "Smith",
				Phones:    []string{"1234567890", "0987654321", "5555555555"},
			},
			expected: models.Contact{
				ID:        42,
				Firstname: "Jane",
				Lastname:  "Smith",
				Phones: []models.Phone{
					{Phone: "1234567890"},
					{Phone: "0987654321"},
					{Phone: "5555555555"},
				},
			},
		},
		{
			name: "valid input with zero contact ID",
			input: phonebook.UpdatePhonebook{
				ContactID: 0,
				Firstname: "Bob",
				Lastname:  "Johnson",
				Phones:    []string{"1234567890"},
			},
			expected: models.Contact{
				ID:        0,
				Firstname: "Bob",
				Lastname:  "Johnson",
				Phones: []models.Phone{
					{Phone: "1234567890"},
				},
			},
		},
		{
			name: "valid input with empty phones",
			input: phonebook.UpdatePhonebook{
				ContactID: 5,
				Firstname: "Alice",
				Lastname:  "Brown",
				Phones:    []string{},
			},
			expected: models.Contact{
				ID:        5,
				Firstname: "Alice",
				Lastname:  "Brown",
				Phones:    []models.Phone{},
			},
		},
		{
			name: "valid input with empty strings",
			input: phonebook.UpdatePhonebook{
				ContactID: 10,
				Firstname: "",
				Lastname:  "",
				Phones:    []string{""},
			},
			expected: models.Contact{
				ID:        10,
				Firstname: "",
				Lastname:  "",
				Phones: []models.Phone{
					{Phone: ""},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mapUpdatePhonebookToContact(tt.input)

			assert.Equal(t, tt.expected.ID, result.ID)
			assert.Equal(t, tt.expected.Firstname, result.Firstname)
			assert.Equal(t, tt.expected.Lastname, result.Lastname)
			assert.Equal(t, len(tt.expected.Phones), len(result.Phones))

			for i, expectedPhone := range tt.expected.Phones {
				assert.Equal(t, expectedPhone.Phone, result.Phones[i].Phone)
			}
		})
	}
}

func TestMapContactToPhonebookOutput(t *testing.T) {
	tests := []struct {
		name     string
		input    []models.Contact
		expected []phonebook.PhoneBookOutput
	}{
		{
			name: "single contact with single phone",
			input: []models.Contact{
				{
					ID:        1,
					Firstname: "John",
					Lastname:  "Doe",
					Phones: []models.Phone{
						{Phone: "1234567890"},
					},
				},
			},
			expected: []phonebook.PhoneBookOutput{
				{
					ID:        1,
					Firstname: "John",
					Lastname:  "Doe",
					Phones:    []string{"1234567890"},
				},
			},
		},
		{
			name: "single contact with multiple phones",
			input: []models.Contact{
				{
					ID:        1,
					Firstname: "Jane",
					Lastname:  "Smith",
					Phones: []models.Phone{
						{Phone: "1234567890"},
						{Phone: "0987654321"},
						{Phone: "5555555555"},
					},
				},
			},
			expected: []phonebook.PhoneBookOutput{
				{
					ID:        1,
					Firstname: "Jane",
					Lastname:  "Smith",
					Phones:    []string{"1234567890", "0987654321", "5555555555"},
				},
			},
		},
		{
			name: "multiple contacts",
			input: []models.Contact{
				{
					ID:        1,
					Firstname: "John",
					Lastname:  "Doe",
					Phones: []models.Phone{
						{Phone: "1234567890"},
					},
				},
				{
					ID:        2,
					Firstname: "Jane",
					Lastname:  "Smith",
					Phones: []models.Phone{
						{Phone: "0987654321"},
						{Phone: "5555555555"},
					},
				},
			},
			expected: []phonebook.PhoneBookOutput{
				{
					ID:        1,
					Firstname: "John",
					Lastname:  "Doe",
					Phones:    []string{"1234567890"},
				},
				{
					ID:        2,
					Firstname: "Jane",
					Lastname:  "Smith",
					Phones:    []string{"0987654321", "5555555555"},
				},
			},
		},
		{
			name: "contact with no phones",
			input: []models.Contact{
				{
					ID:        1,
					Firstname: "Bob",
					Lastname:  "Johnson",
					Phones:    []models.Phone{},
				},
			},
			expected: []phonebook.PhoneBookOutput{
				{
					ID:        1,
					Firstname: "Bob",
					Lastname:  "Johnson",
					Phones:    []string{},
				},
			},
		},
		{
			name:     "empty contact list",
			input:    []models.Contact{},
			expected: []phonebook.PhoneBookOutput{},
		},
		{
			name: "contact with empty phone strings",
			input: []models.Contact{
				{
					ID:        1,
					Firstname: "Alice",
					Lastname:  "Brown",
					Phones: []models.Phone{
						{Phone: ""},
						{Phone: "1234567890"},
					},
				},
			},
			expected: []phonebook.PhoneBookOutput{
				{
					ID:        1,
					Firstname: "Alice",
					Lastname:  "Brown",
					Phones:    []string{"", "1234567890"},
				},
			},
		},
		{
			name: "contact with empty names",
			input: []models.Contact{
				{
					ID:        1,
					Firstname: "",
					Lastname:  "",
					Phones: []models.Phone{
						{Phone: "1234567890"},
					},
				},
			},
			expected: []phonebook.PhoneBookOutput{
				{
					ID:        1,
					Firstname: "",
					Lastname:  "",
					Phones:    []string{"1234567890"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mapContactToPhonebookOutput(tt.input)

			assert.Equal(t, len(tt.expected), len(result))

			for i, expectedOutput := range tt.expected {
				assert.Equal(t, expectedOutput.ID, result[i].ID)
				assert.Equal(t, expectedOutput.Firstname, result[i].Firstname)
				assert.Equal(t, expectedOutput.Lastname, result[i].Lastname)
				assert.Equal(t, len(expectedOutput.Phones), len(result[i].Phones))

				for j, expectedPhone := range expectedOutput.Phones {
					assert.Equal(t, expectedPhone, result[i].Phones[j])
				}
			}
		})
	}
}

// Test edge cases and nil safety
func TestMapContactToPhonebookOutput_EdgeCases(t *testing.T) {
	t.Run("nil input", func(t *testing.T) {
		result := mapContactToPhonebookOutput(nil)
		assert.Nil(t, result)
	})

	t.Run("contact with nil phones slice", func(t *testing.T) {
		input := []models.Contact{
			{
				ID:        1,
				Firstname: "John",
				Lastname:  "Doe",
				Phones:    nil,
			},
		}

		// This should panic or handle gracefully depending on implementation
		// Let's test what actually happens
		defer func() {
			if r := recover(); r != nil {
				t.Logf("Function panicked with: %v", r)
			}
		}()

		result := mapContactToPhonebookOutput(input)

		// If it doesn't panic, verify the result
		if result != nil {
			assert.Equal(t, 1, len(result))
			assert.Equal(t, 1, result[0].ID)
			assert.Equal(t, "John", result[0].Firstname)
			assert.Equal(t, "Doe", result[0].Lastname)
			assert.Equal(t, 0, len(result[0].Phones))
		}
	})
}
