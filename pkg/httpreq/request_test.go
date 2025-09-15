package httpreq

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestInput represents a test struct for parsing and validation
type TestInput struct {
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
	Age   int    `validate:"min=18"`
}

// TestInputOptional represents a test struct with optional fields
type TestInputOptional struct {
	Name  string `validate:"omitempty"`
	Email string `validate:"omitempty,email"`
	Age   int    `validate:"omitempty,min=0"`
}

func TestParseAndValidateInput(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    string
		expectedResult *TestInput
		expectedStatus int
		expectedError  bool
	}{
		{
			name:           "valid input",
			requestBody:    `{"name":"John Doe","email":"john@example.com","age":25}`,
			expectedResult: &TestInput{Name: "John Doe", Email: "john@example.com", Age: 25},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "invalid JSON",
			requestBody:    `{"name":"John Doe","email":"john@example.com","age":25`,
			expectedResult: nil,
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:           "empty body",
			requestBody:    "",
			expectedResult: nil,
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
		{
			name:           "missing required field",
			requestBody:    `{"email":"john@example.com","age":25}`,
			expectedResult: nil,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedError:  true,
		},
		{
			name:           "invalid email format",
			requestBody:    `{"name":"John Doe","email":"invalid-email","age":25}`,
			expectedResult: nil,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedError:  true,
		},
		{
			name:           "age below minimum",
			requestBody:    `{"name":"John Doe","email":"john@example.com","age":15}`,
			expectedResult: nil,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedError:  true,
		},
		{
			name:           "multiple validation errors",
			requestBody:    `{"name":"","email":"invalid-email","age":10}`,
			expectedResult: nil,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			
			// Create response recorder
			w := httptest.NewRecorder()
			
			// Call ParseAndValidateInput
			result := ParseAndValidateInput[TestInput](w, req)
			
			// Check result
			if tt.expectedError {
				if result != nil {
					t.Errorf("ParseAndValidateInput() = %v, expected nil", result)
				}
				
				// Check status code
				if w.Code != tt.expectedStatus {
					t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
				}
			} else {
				if result == nil {
					t.Errorf("ParseAndValidateInput() = nil, expected %v", tt.expectedResult)
				} else if *result != *tt.expectedResult {
					t.Errorf("ParseAndValidateInput() = %v, expected %v", *result, *tt.expectedResult)
				}
			}
		})
	}
}

func TestParseAndValidateInputWithOptionalFields(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    string
		expectedResult *TestInputOptional
		expectedStatus int
		expectedError  bool
	}{
		{
			name:           "valid input with all fields",
			requestBody:    `{"name":"John Doe","email":"john@example.com","age":25}`,
			expectedResult: &TestInputOptional{Name: "John Doe", Email: "john@example.com", Age: 25},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "valid input with empty fields",
			requestBody:    `{"name":"","email":"","age":0}`,
			expectedResult: &TestInputOptional{Name: "", Email: "", Age: 0},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "valid input with partial fields",
			requestBody:    `{"name":"John Doe"}`,
			expectedResult: &TestInputOptional{Name: "John Doe", Email: "", Age: 0},
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "invalid email format",
			requestBody:    `{"name":"John Doe","email":"invalid-email","age":25}`,
			expectedResult: nil,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			
			// Create response recorder
			w := httptest.NewRecorder()
			
			// Call ParseAndValidateInput
			result := ParseAndValidateInput[TestInputOptional](w, req)
			
			// Check result
			if tt.expectedError {
				if result != nil {
					t.Errorf("ParseAndValidateInput() = %v, expected nil", result)
				}
				
				// Check status code
				if w.Code != tt.expectedStatus {
					t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
				}
			} else {
				if result == nil {
					t.Errorf("ParseAndValidateInput() = nil, expected %v", tt.expectedResult)
				} else if *result != *tt.expectedResult {
					t.Errorf("ParseAndValidateInput() = %v, expected %v", *result, *tt.expectedResult)
				}
			}
		})
	}
}

func TestParseAndValidateInputWithDifferentContentTypes(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		requestBody string
		expectError bool
	}{
		{
			name:        "application/json",
			contentType: "application/json",
			requestBody: `{"name":"John Doe","email":"john@example.com","age":25}`,
			expectError: false,
		},
		{
			name:        "application/json with charset",
			contentType: "application/json; charset=utf-8",
			requestBody: `{"name":"John Doe","email":"john@example.com","age":25}`,
			expectError: false,
		},
		{
			name:        "text/plain",
			contentType: "text/plain",
			requestBody: `{"name":"John Doe","email":"john@example.com","age":25}`,
			expectError: false, // JSON parsing doesn't depend on content type
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(tt.requestBody))
			req.Header.Set("Content-Type", tt.contentType)
			
			// Create response recorder
			w := httptest.NewRecorder()
			
			// Call ParseAndValidateInput
			result := ParseAndValidateInput[TestInput](w, req)
			
			// Check result
			if tt.expectError {
				if result != nil {
					t.Errorf("ParseAndValidateInput() = %v, expected nil", result)
				}
				if w.Code != http.StatusBadRequest {
					t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
				}
			} else {
				if result == nil {
					t.Errorf("ParseAndValidateInput() = nil, expected valid result")
				}
			}
		})
	}
}

func TestParseAndValidateInputWithLargeBody(t *testing.T) {
	// Create a large JSON body
	largeData := make(map[string]interface{})
	for i := 0; i < 1000; i++ {
		largeData[fmt.Sprintf("field_%d", i)] = fmt.Sprintf("value_%d", i)
	}
	
	largeJSON, err := json.Marshal(largeData)
	if err != nil {
		t.Fatalf("Failed to marshal large data: %v", err)
	}
	
	// Create request with large body
	req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBuffer(largeJSON))
	req.Header.Set("Content-Type", "application/json")
	
	// Create response recorder
	w := httptest.NewRecorder()
	
	// Call ParseAndValidateInput with a simple struct
	type SimpleInput struct {
		Field1 string `validate:"omitempty"`
	}
	
	result := ParseAndValidateInput[SimpleInput](w, req)
	
	// Should not panic and should handle large body gracefully
	if result == nil {
		t.Errorf("ParseAndValidateInput() = nil, expected valid result")
	}
}

func TestParseAndValidateInputWithMalformedJSON(t *testing.T) {
	malformedJSONTests := []struct {
		name        string
		requestBody string
	}{
		{
			name:        "missing closing brace",
			requestBody: `{"name":"John Doe","email":"john@example.com","age":25`,
		},
		{
			name:        "extra comma",
			requestBody: `{"name":"John Doe","email":"john@example.com","age":25,}`,
		},
		{
			name:        "invalid escape sequence",
			requestBody: `{"name":"John Doe","email":"john@example.com","age":25,"invalid":"\x"}`,
		},
		{
			name:        "invalid unicode escape",
			requestBody: "{\"name\":\"John\\uZZZZDoe\",\"email\":\"john@example.com\",\"age\":25}",
		},
	}

	for _, tt := range malformedJSONTests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewBufferString(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			
			// Create response recorder
			w := httptest.NewRecorder()
			
			// Call ParseAndValidateInput
			result := ParseAndValidateInput[TestInput](w, req)
			
			// Should return nil and set bad request status
			if result != nil {
				t.Errorf("ParseAndValidateInput() = %v, expected nil", result)
			}
			
			if w.Code != http.StatusBadRequest {
				t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

