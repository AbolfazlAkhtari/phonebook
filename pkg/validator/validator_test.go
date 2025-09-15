package validator

import (
	"testing"
)

// TestStruct represents a struct for testing validation
type TestStruct struct {
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
	Age   int    `validate:"min=18,max=100"`
}

// TestStructOptional represents a struct with optional fields
type TestStructOptional struct {
	Name  string `validate:"omitempty"`
	Email string `validate:"omitempty,email"`
	Age   int    `validate:"omitempty,min=0"`
}

// TestStructNoValidation represents a struct without validation tags
type TestStructNoValidation struct {
	Name  string
	Email string
	Age   int
}

func TestValidateData(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected map[string]string
	}{
		{
			name: "valid struct",
			input: TestStruct{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			expected: nil,
		},
		{
			name: "missing required name",
			input: TestStruct{
				Email: "john@example.com",
				Age:   25,
			},
			expected: map[string]string{
				"Name": "Key: 'TestStruct.Name' Error:Field validation for 'Name' failed on the 'required' tag",
			},
		},
		{
			name: "invalid email format",
			input: TestStruct{
				Name:  "John Doe",
				Email: "invalid-email",
				Age:   25,
			},
			expected: map[string]string{
				"Email": "Key: 'TestStruct.Email' Error:Field validation for 'Email' failed on the 'email' tag",
			},
		},
		{
			name: "age below minimum",
			input: TestStruct{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   15,
			},
			expected: map[string]string{
				"Age": "Key: 'TestStruct.Age' Error:Field validation for 'Age' failed on the 'min' tag",
			},
		},
		{
			name: "age above maximum",
			input: TestStruct{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   150,
			},
			expected: map[string]string{
				"Age": "Key: 'TestStruct.Age' Error:Field validation for 'Age' failed on the 'max' tag",
			},
		},
		{
			name: "multiple validation errors",
			input: TestStruct{
				Name:  "",
				Email: "invalid-email",
				Age:   10,
			},
			expected: map[string]string{
				"Name":  "Key: 'TestStruct.Name' Error:Field validation for 'Name' failed on the 'required' tag",
				"Email": "Key: 'TestStruct.Email' Error:Field validation for 'Email' failed on the 'email' tag",
				"Age":   "Key: 'TestStruct.Age' Error:Field validation for 'Age' failed on the 'min' tag",
			},
		},
		{
			name: "struct with optional fields - all empty",
			input: TestStructOptional{
				Name:  "",
				Email: "",
				Age:   0,
			},
			expected: nil,
		},
		{
			name: "struct with optional fields - invalid email",
			input: TestStructOptional{
				Name:  "John",
				Email: "invalid-email",
				Age:   25,
			},
			expected: map[string]string{
				"Email": "Key: 'TestStructOptional.Email' Error:Field validation for 'Email' failed on the 'email' tag",
			},
		},
		{
			name: "struct without validation tags",
			input: TestStructNoValidation{
				Name:  "",
				Email: "invalid-email",
				Age:   -5,
			},
			expected: nil,
		},
		{
			name:     "nil input",
			input:    nil,
			expected: nil,
		},
		{
			name:     "non-struct input",
			input:    "string input",
			expected: nil,
		},
		{
			name:     "integer input",
			input:    42,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateData(tt.input)
			
			if tt.expected == nil {
				if result != nil {
					t.Errorf("ValidateData() = %v, expected nil", result)
				}
				return
			}
			
			if result == nil {
				t.Errorf("ValidateData() = nil, expected %v", tt.expected)
				return
			}
			
			if len(result) != len(tt.expected) {
				t.Errorf("ValidateData() returned %d errors, expected %d", len(result), len(tt.expected))
			}
			
			for field, expectedError := range tt.expected {
				if actualError, exists := result[field]; !exists {
					t.Errorf("ValidateData() missing error for field %s", field)
				} else if actualError != expectedError {
					t.Errorf("ValidateData() error for field %s = %v, expected %v", field, actualError, expectedError)
				}
			}
		})
	}
}

func TestValidateDataWithPointer(t *testing.T) {
	validStruct := &TestStruct{
		Name:  "John Doe",
		Email: "john@example.com",
		Age:   25,
	}
	
	result := ValidateData(validStruct)
	if result != nil {
		t.Errorf("ValidateData() with valid pointer struct = %v, expected nil", result)
	}
	
	invalidStruct := &TestStruct{
		Name:  "",
		Email: "invalid-email",
		Age:   10,
	}
	
	result = ValidateData(invalidStruct)
	if result == nil {
		t.Errorf("ValidateData() with invalid pointer struct = nil, expected errors")
	}
	
	expectedFields := []string{"Name", "Email", "Age"}
	for _, field := range expectedFields {
		if _, exists := result[field]; !exists {
			t.Errorf("ValidateData() missing error for field %s", field)
		}
	}
}
