package validator

import (
	"github.com/go-playground/validator/v10"
)

func ValidateData(input any) map[string]string {
	validate := validator.New()
	validationError := validate.Struct(input)

	allErrors := make(map[string]string)

	if validationError != nil {
		// Check if it's a ValidationErrors type
		if validationErrors, ok := validationError.(validator.ValidationErrors); ok {
			for _, err := range validationErrors {
				allErrors[err.Field()] = err.Error()
			}
			return allErrors
		}
		// For other types of validation errors (like InvalidValidationError for nil input)
		// we return nil since there's nothing to validate
	}

	return nil
}
