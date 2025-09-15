package httpres

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTemplate(t *testing.T) {
	template := Template{
		Code:    200,
		Message: "Success",
		Data:    map[string]string{"key": "value"},
	}
	
	// Test JSON marshaling
	jsonData, err := json.Marshal(template)
	if err != nil {
		t.Fatalf("Failed to marshal template: %v", err)
	}
	
	var unmarshaled Template
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal template: %v", err)
	}
	
	if unmarshaled.Code != template.Code {
		t.Errorf("Expected Code %d, got %d", template.Code, unmarshaled.Code)
	}
	
	if unmarshaled.Message != template.Message {
		t.Errorf("Expected Message %s, got %s", template.Message, unmarshaled.Message)
	}
}

func TestSendResponse(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		data           any
		customMessage  *string
		expectedCode   int
		expectedMsg    string
		expectedData   any
	}{
		{
			name:         "success response with custom message",
			statusCode:   http.StatusOK,
			data:         map[string]string{"message": "test"},
			customMessage: stringPtr("Custom success message"),
			expectedCode: http.StatusOK,
			expectedMsg:  "Custom success message",
			expectedData: map[string]string{"message": "test"},
		},
		{
			name:         "success response with default message",
			statusCode:   http.StatusOK,
			data:         map[string]string{"message": "test"},
			customMessage: nil,
			expectedCode: http.StatusOK,
			expectedMsg:  "OK",
			expectedData: map[string]string{"message": "test"},
		},
		{
			name:         "bad request response",
			statusCode:   http.StatusBadRequest,
			data:         nil,
			customMessage: stringPtr("Invalid input"),
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "Invalid input",
			expectedData: nil,
		},
		{
			name:         "internal server error with default message",
			statusCode:   http.StatusInternalServerError,
			data:         nil,
			customMessage: nil,
			expectedCode: http.StatusInternalServerError,
			expectedMsg:  "Internal Server Error",
			expectedData: nil,
		},
		{
			name:         "validation errors response",
			statusCode:   http.StatusUnprocessableEntity,
			data:         map[string]string{"field": "error message"},
			customMessage: nil,
			expectedCode: http.StatusUnprocessableEntity,
			expectedMsg:  "Unprocessable Entity",
			expectedData: map[string]string{"field": "error message"},
		},
		{
			name:         "response with complex data",
			statusCode:   http.StatusOK,
			data:         map[string]interface{}{"users": []string{"user1", "user2"}, "count": 2},
			customMessage: nil,
			expectedCode: http.StatusOK,
			expectedMsg:  "OK",
			expectedData: map[string]interface{}{"users": []interface{}{"user1", "user2"}, "count": float64(2)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a response recorder
			w := httptest.NewRecorder()
			
			// Call SendResponse
			SendResponse(w, tt.statusCode, tt.data, tt.customMessage)
			
			// Check status code
			if w.Code != tt.expectedCode {
				t.Errorf("Expected status code %d, got %d", tt.expectedCode, w.Code)
			}
			
			// Check content type
			contentType := w.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Expected Content-Type application/json, got %s", contentType)
			}
			
			// Parse response body
			var response Template
			err := json.Unmarshal(w.Body.Bytes(), &response)
			if err != nil {
				t.Fatalf("Failed to unmarshal response: %v", err)
			}
			
			// Check response fields
			if response.Code != tt.expectedCode {
				t.Errorf("Expected response code %d, got %d", tt.expectedCode, response.Code)
			}
			
			if response.Message != tt.expectedMsg {
				t.Errorf("Expected message %s, got %s", tt.expectedMsg, response.Message)
			}
			
			// Compare data (handle JSON unmarshaling differences)
			if tt.expectedData != nil {
				expectedJSON, _ := json.Marshal(tt.expectedData)
				actualJSON, _ := json.Marshal(response.Data)
				if !bytes.Equal(expectedJSON, actualJSON) {
					t.Errorf("Expected data %s, got %s", string(expectedJSON), string(actualJSON))
				}
			} else if response.Data != nil {
				t.Errorf("Expected nil data, got %v", response.Data)
			}
		})
	}
}

func TestSendResponseWithUnmarshallableData(t *testing.T) {
	// Create a response recorder
	w := httptest.NewRecorder()
	
	// Create data that cannot be marshaled to JSON (circular reference)
	type Circular struct {
		Self *Circular
	}
	circular := &Circular{}
	circular.Self = circular
	
	// This should not panic and should handle the error gracefully
	SendResponse(w, http.StatusOK, circular, nil)
	
	// The response should still be written, but the data field might be nil or empty
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestSendResponseWriteError(t *testing.T) {
	// Create a custom response writer that fails on Write
	w := &failingResponseWriter{}
	
	// This should not panic and should handle the write error gracefully
	SendResponse(w, http.StatusOK, map[string]string{"test": "data"}, nil)
	
	// The function should complete without panicking
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}

// failingResponseWriter is a ResponseWriter that fails on Write
type failingResponseWriter struct {
	header http.Header
	status int
}

func (f *failingResponseWriter) Header() http.Header {
	if f.header == nil {
		f.header = make(http.Header)
	}
	return f.header
}

func (f *failingResponseWriter) Write([]byte) (int, error) {
	return 0, &testError{msg: "write failed"}
}

func (f *failingResponseWriter) WriteHeader(statusCode int) {
	f.status = statusCode
}

// testError is a custom error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
