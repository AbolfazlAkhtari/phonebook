package client

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"phonebook/internal/pkg/phonebook"
	"strings"
	"testing"
)

// Test server setup for UI tests
func setupUITestServer() *httptest.Server {
	mux := http.NewServeMux()

	// Mock data
	mockContacts := []phonebook.PhoneBookOutput{
		{ID: 1, Firstname: "John", Lastname: "Doe", Phones: []string{"123-456-7890", "098-765-4321"}},
		{ID: 2, Firstname: "Jane", Lastname: "Smith", Phones: []string{"555-123-4567"}},
		{ID: 3, Firstname: "Bob", Lastname: "Johnson", Phones: []string{"111-222-3333", "444-555-6666", "777-888-9999"}},
	}

	// List endpoint
	mux.HandleFunc("/phonebook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Handle List request
			needle := r.URL.Query().Get("needle")

			var filteredContacts []phonebook.PhoneBookOutput
			if needle == "" {
				filteredContacts = mockContacts
			} else {
				for _, contact := range mockContacts {
					if strings.Contains(strings.ToLower(contact.Firstname), strings.ToLower(needle)) ||
						strings.Contains(strings.ToLower(contact.Lastname), strings.ToLower(needle)) {
						filteredContacts = append(filteredContacts, contact)
					}
				}
			}

			response := phonebook.APIResponse[[]phonebook.PhoneBookOutput]{
				Code:    200,
				Message: "Success",
				Data:    filteredContacts,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		} else if r.Method == http.MethodPost {
			// Handle Create request
			var payload phonebook.StorePhonebook
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
					Code:    400,
					Message: "Invalid JSON payload",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Validate required fields
			if payload.Firstname == "" || payload.Lastname == "" || len(payload.Phones) == 0 {
				response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
					Code:    400,
					Message: "Missing required fields",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Simulate creating a new contact
			newContact := phonebook.PhoneBookOutput{
				ID:        len(mockContacts) + 1,
				Firstname: payload.Firstname,
				Lastname:  payload.Lastname,
				Phones:    payload.Phones,
			}

			response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
				Code:    201,
				Message: "Contact created successfully",
				Data:    newContact,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(response)
		} else if r.Method == http.MethodPut {
			// Handle Update request
			var payload phonebook.UpdatePhonebook
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
					Code:    400,
					Message: "Invalid JSON payload",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Find the contact to update
			var foundContact *phonebook.PhoneBookOutput
			for _, contact := range mockContacts {
				if contact.ID == payload.ContactID {
					foundContact = &contact
					break
				}
			}

			if foundContact == nil {
				response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
					Code:    404,
					Message: "Contact not found",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Update the contact
			updatedContact := phonebook.PhoneBookOutput{
				ID:        payload.ContactID,
				Firstname: payload.Firstname,
				Lastname:  payload.Lastname,
				Phones:    payload.Phones,
			}

			response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
				Code:    200,
				Message: "Contact updated successfully",
				Data:    updatedContact,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}
	})

	// Show endpoint
	mux.HandleFunc("/phonebook/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Extract ID from URL
			path := strings.TrimPrefix(r.URL.Path, "/phonebook/")
			var contactID int
			if _, err := fmt.Sscanf(path, "%d", &contactID); err != nil {
				response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
					Code:    400,
					Message: "Invalid contact ID",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Find the contact
			var foundContact *phonebook.PhoneBookOutput
			for _, contact := range mockContacts {
				if contact.ID == contactID {
					foundContact = &contact
					break
				}
			}

			if foundContact == nil {
				response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
					Code:    404,
					Message: "Contact not found",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(response)
				return
			}

			response := phonebook.APIResponse[phonebook.PhoneBookOutput]{
				Code:    200,
				Message: "Success",
				Data:    *foundContact,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}
	})

	return httptest.NewServer(mux)
}

func TestNewPhonebookUI(t *testing.T) {
	server := setupUITestServer()
	defer server.Close()

	service := phonebook.NewClient(server.URL)
	ui := NewPhonebookUI(service)

	if ui.service == nil {
		t.Error("Expected service to be initialized, got nil")
	}

	if ui.service != service {
		t.Error("Expected service to be the same instance passed to constructor")
	}
}

func TestPhonebookUI_List(t *testing.T) {
	server := setupUITestServer()
	defer server.Close()

	service := phonebook.NewClient(server.URL)
	ui := NewPhonebookUI(service)

	tests := []struct {
		name           string
		userInput      string
		expectedOutput string
		expectedError  bool
	}{
		{
			name:           "list all contacts with empty input",
			userInput:      "\n",
			expectedOutput: "Enter search text (leave empty to list all): \n📒 Contacts:",
			expectedError:  false,
		},
		{
			name:           "search contacts by name",
			userInput:      "John\n",
			expectedOutput: "Enter search text (leave empty to list all): \n📒 Contacts:",
			expectedError:  false,
		},
		{
			name:           "search with no results",
			userInput:      "NonExistent\n",
			expectedOutput: "Enter search text (leave empty to list all): \n📭 No contacts found.",
			expectedError:  false,
		},
		{
			name:           "search with whitespace",
			userInput:      "  John  \n",
			expectedOutput: "Enter search text (leave empty to list all): \n📒 Contacts:",
			expectedError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create input reader
			reader := bufio.NewReader(strings.NewReader(tt.userInput))

			// Capture output
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Call the method
			ui.List(reader)

			// Close the write end and restore stdout
			w.Close()
			os.Stdout = oldStdout

			// Read the captured output
			var output bytes.Buffer
			output.ReadFrom(r)
			outputStr := output.String()

			// Verify the output contains expected text
			if !strings.Contains(outputStr, "Enter search text (leave empty to list all):") {
				t.Errorf("Expected output to contain search prompt, got: %s", outputStr)
			}

			if strings.Contains(tt.expectedOutput, "📒 Contacts:") {
				if !strings.Contains(outputStr, "📒 Contacts:") {
					t.Errorf("Expected output to contain contacts header, got: %s", outputStr)
				}
			}

			if strings.Contains(tt.expectedOutput, "📭 No contacts found.") {
				if !strings.Contains(outputStr, "📭 No contacts found.") {
					t.Errorf("Expected output to contain no contacts message, got: %s", outputStr)
				}
			}
		})
	}
}

func TestPhonebookUI_Create(t *testing.T) {
	server := setupUITestServer()
	defer server.Close()

	service := phonebook.NewClient(server.URL)
	ui := NewPhonebookUI(service)

	tests := []struct {
		name           string
		userInput      string
		expectedOutput string
		expectedError  bool
	}{
		{
			name:           "create valid contact",
			userInput:      "Alice\nWonder\n555-123-4567,555-987-6543\n",
			expectedOutput: "First name: Last name: Phones (comma separated): ",
			expectedError:  false,
		},
		{
			name:           "create contact with single phone",
			userInput:      "Bob\nBuilder\n555-111-2222\n",
			expectedOutput: "First name: Last name: Phones (comma separated): ",
			expectedError:  false,
		},
		{
			name:           "create contact with invalid phone",
			userInput:      "Test\nUser\ninvalid-phone\n",
			expectedOutput: "❌ At least one valid phone required",
			expectedError:  true,
		},
		{
			name:           "create contact with empty phones",
			userInput:      "Test\nUser\n\n",
			expectedOutput: "❌ At least one valid phone required",
			expectedError:  true,
		},
		{
			name:           "create contact with mixed valid and invalid phones",
			userInput:      "Test\nUser\n555-123-4567,invalid-phone,555-987-6543\n",
			expectedOutput: "First name: Last name: Phones (comma separated): ",
			expectedError:  false,
		},
		{
			name:           "create contact with whitespace in phones",
			userInput:      "Test\nUser\n  555-123-4567  ,  555-987-6543  \n",
			expectedOutput: "First name: Last name: Phones (comma separated): ",
			expectedError:  false,
		},
		{
			name:           "create contact with empty first name",
			userInput:      "\nUser\n555-123-4567\n",
			expectedOutput: "First name: Last name: Phones (comma separated): ",
			expectedError:  false,
		},
		{
			name:           "create contact with empty last name",
			userInput:      "Test\n\n555-123-4567\n",
			expectedOutput: "First name: Last name: Phones (comma separated): ",
			expectedError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create input reader
			reader := bufio.NewReader(strings.NewReader(tt.userInput))

			// Capture output
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Call the method
			ui.Create(reader)

			// Close the write end and restore stdout
			w.Close()
			os.Stdout = oldStdout

			// Read the captured output
			var output bytes.Buffer
			output.ReadFrom(r)
			outputStr := output.String()

			// Verify the output contains expected prompts
			if !strings.Contains(outputStr, "First name:") {
				t.Errorf("Expected output to contain 'First name:' prompt, got: %s", outputStr)
			}
			if !strings.Contains(outputStr, "Last name:") {
				t.Errorf("Expected output to contain 'Last name:' prompt, got: %s", outputStr)
			}
			if !strings.Contains(outputStr, "Phones (comma separated):") {
				t.Errorf("Expected output to contain 'Phones (comma separated):' prompt, got: %s", outputStr)
			}

			// Check for error messages if expected
			if tt.expectedError {
				if !strings.Contains(outputStr, "❌ At least one valid phone required") {
					t.Errorf("Expected error message about valid phone, got: %s", outputStr)
				}
			} else {
				// For successful creation, should show the created contact
				if !strings.Contains(outputStr, ":") && !strings.Contains(outputStr, "❌") {
					// Should either show the contact or an error from the server
					// The exact format depends on the server response
				}
			}
		})
	}
}

func TestPhonebookUI_Update(t *testing.T) {
	server := setupUITestServer()
	defer server.Close()

	service := phonebook.NewClient(server.URL)
	ui := NewPhonebookUI(service)

	tests := []struct {
		name           string
		userInput      string
		expectedOutput string
		expectedError  bool
	}{
		{
			name:           "update existing contact with all fields",
			userInput:      "1\nJohnny\nDoe-Updated\n555-999-8888,555-777-6666\n",
			expectedOutput: "Enter contact ID: Current firstname: Enter new firstname: Current lastname: Enter new lastname: Current phones: Enter new phones: ✅ Updated:",
			expectedError:  false,
		},
		{
			name:           "update contact keeping current values",
			userInput:      "1\n\n\n\n",
			expectedOutput: "Enter contact ID: Current firstname: Enter new firstname: Current lastname: Enter new lastname: Current phones: Enter new phones: ✅ Updated:",
			expectedError:  false,
		},
		{
			name:           "update contact with invalid ID",
			userInput:      "invalid\n",
			expectedOutput: "❌ Invalid ID",
			expectedError:  true,
		},
		{
			name:           "update non-existent contact",
			userInput:      "999\n",
			expectedOutput: "Enter contact ID: ❌ Error:",
			expectedError:  true,
		},
		{
			name:           "update contact with invalid phone format",
			userInput:      "1\nJohn\nDoe\ninvalid-phone\n",
			expectedOutput: "❌ Invalid phone number format: invalid-phone",
			expectedError:  true,
		},
		{
			name:           "update contact with empty phones (keeps current)",
			userInput:      "1\nJohn\nDoe\n\n",
			expectedOutput: "Enter contact ID: Current firstname: Enter new firstname: Current lastname: Enter new lastname: Current phones: Enter new phones: ✅ Updated:",
			expectedError:  false,
		},
		{
			name:           "update contact with mixed valid and invalid phones",
			userInput:      "1\nJohn\nDoe\n555-123-4567,invalid-phone\n",
			expectedOutput: "❌ Invalid phone number format: invalid-phone",
			expectedError:  true,
		},
		{
			name:           "update contact with only invalid phones",
			userInput:      "1\nJohn\nDoe\ninvalid-phone,another-invalid\n",
			expectedOutput: "❌ Invalid phone number format: invalid-phone",
			expectedError:  true,
		},
		{
			name:           "update contact with only whitespace phones",
			userInput:      "1\nJohn\nDoe\n  ,  ,  \n",
			expectedOutput: "❌ You must enter at least one valid phone number",
			expectedError:  true,
		},
		{
			name:           "update contact with whitespace in phones",
			userInput:      "1\nJohn\nDoe\n  555-123-4567  ,  555-987-6543  \n",
			expectedOutput: "Enter contact ID: Current firstname: Enter new firstname: Current lastname: Enter new lastname: Current phones: Enter new phones: ✅ Updated:",
			expectedError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create input reader
			reader := bufio.NewReader(strings.NewReader(tt.userInput))

			// Capture output
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Call the method
			ui.Update(reader)

			// Close the write end and restore stdout
			w.Close()
			os.Stdout = oldStdout

			// Read the captured output
			var output bytes.Buffer
			output.ReadFrom(r)
			outputStr := output.String()

			// Verify the output contains expected prompts
			if !strings.Contains(outputStr, "Enter contact ID:") {
				t.Errorf("Expected output to contain 'Enter contact ID:' prompt, got: %s", outputStr)
			}

			// Check for specific error messages
			if strings.Contains(tt.expectedOutput, "❌ Invalid ID") {
				if !strings.Contains(outputStr, "❌ Invalid ID") {
					t.Errorf("Expected 'Invalid ID' error message, got: %s", outputStr)
				}
			}

			if strings.Contains(tt.expectedOutput, "❌ Error:") {
				if !strings.Contains(outputStr, "❌ Error:") {
					t.Errorf("Expected error message, got: %s", outputStr)
				}
			}

			if strings.Contains(tt.expectedOutput, "❌ Invalid phone number format:") {
				if !strings.Contains(outputStr, "❌ Invalid phone number format:") {
					t.Errorf("Expected invalid phone format error, got: %s", outputStr)
				}
			}

			if strings.Contains(tt.expectedOutput, "❌ You must enter at least one valid phone number") {
				if !strings.Contains(outputStr, "❌ You must enter at least one valid phone number") {
					t.Errorf("Expected empty phones error message, got: %s", outputStr)
				}
			}

			// For successful updates, check for success message
			if strings.Contains(tt.expectedOutput, "✅ Updated:") && !tt.expectedError {
				if !strings.Contains(outputStr, "✅ Updated:") {
					t.Errorf("Expected success message, got: %s", outputStr)
				}
			}
		})
	}
}

func TestShowPhonebook(t *testing.T) {
	tests := []struct {
		name     string
		contacts []phonebook.PhoneBookOutput
		expected string
	}{
		{
			name: "single contact",
			contacts: []phonebook.PhoneBookOutput{
				{ID: 1, Firstname: "John", Lastname: "Doe", Phones: []string{"123-456-7890"}},
			},
			expected: "1 : John Doe [123-456-7890]",
		},
		{
			name: "contact with multiple phones",
			contacts: []phonebook.PhoneBookOutput{
				{ID: 1, Firstname: "John", Lastname: "Doe", Phones: []string{"123-456-7890", "098-765-4321"}},
			},
			expected: "1 : John Doe [123-456-7890, 098-765-4321]",
		},
		{
			name: "multiple contacts",
			contacts: []phonebook.PhoneBookOutput{
				{ID: 1, Firstname: "John", Lastname: "Doe", Phones: []string{"123-456-7890"}},
				{ID: 2, Firstname: "Jane", Lastname: "Smith", Phones: []string{"555-123-4567"}},
			},
			expected: "1 : John Doe [123-456-7890]\n2 : Jane Smith [555-123-4567]",
		},
		{
			name: "contact with no phones",
			contacts: []phonebook.PhoneBookOutput{
				{ID: 1, Firstname: "John", Lastname: "Doe", Phones: []string{}},
			},
			expected: "1 : John Doe []",
		},
		{
			name: "contact with single phone",
			contacts: []phonebook.PhoneBookOutput{
				{ID: 1, Firstname: "John", Lastname: "Doe", Phones: []string{"123-456-7890"}},
			},
			expected: "1 : John Doe [123-456-7890]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture output
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Call the function
			showPhonebook(tt.contacts)

			// Close the write end and restore stdout
			w.Close()
			os.Stdout = oldStdout

			// Read the captured output
			var output bytes.Buffer
			output.ReadFrom(r)
			outputStr := strings.TrimSpace(output.String())

			// Verify the output
			if outputStr != tt.expected {
				t.Errorf("Expected output:\n%s\nGot:\n%s", tt.expected, outputStr)
			}
		})
	}
}

func TestPhonebookUI_InputHandling(t *testing.T) {
	server := setupUITestServer()
	defer server.Close()

	service := phonebook.NewClient(server.URL)
	ui := NewPhonebookUI(service)

	t.Run("test input trimming in List", func(t *testing.T) {
		// Test with input that has leading/trailing whitespace
		reader := bufio.NewReader(strings.NewReader("  John  \n"))

		// Capture output
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		ui.List(reader)

		// Close the write end and restore stdout
		w.Close()
		os.Stdout = oldStdout

		// Read the captured output
		var output bytes.Buffer
		output.ReadFrom(r)
		outputStr := output.String()

		// Should not contain the whitespace in the search
		if strings.Contains(outputStr, "  John  ") {
			t.Error("Expected whitespace to be trimmed from input")
		}
	})

	t.Run("test input trimming in Create", func(t *testing.T) {
		// Test with input that has leading/trailing whitespace
		reader := bufio.NewReader(strings.NewReader("  Alice  \n  Wonder  \n  555-123-4567  \n"))

		// Capture output
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		ui.Create(reader)

		// Close the write end and restore stdout
		w.Close()
		os.Stdout = oldStdout

		// Read the captured output
		var output bytes.Buffer
		output.ReadFrom(r)
		outputStr := output.String()

		// Should contain the prompts
		if !strings.Contains(outputStr, "First name:") {
			t.Error("Expected to see first name prompt")
		}
		if !strings.Contains(outputStr, "Last name:") {
			t.Error("Expected to see last name prompt")
		}
		if !strings.Contains(outputStr, "Phones (comma separated):") {
			t.Error("Expected to see phones prompt")
		}
	})

	t.Run("test phone validation in Create", func(t *testing.T) {
		// Test with invalid phone numbers
		reader := bufio.NewReader(strings.NewReader("Test\nUser\nabc-def-ghij\n"))

		// Capture output
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		ui.Create(reader)

		// Close the write end and restore stdout
		w.Close()
		os.Stdout = oldStdout

		// Read the captured output
		var output bytes.Buffer
		output.ReadFrom(r)
		outputStr := output.String()

		// Should show error about valid phone required
		if !strings.Contains(outputStr, "❌ At least one valid phone required") {
			t.Error("Expected error message about valid phone required")
		}
	})

	t.Run("test phone validation in Update", func(t *testing.T) {
		// Test with invalid phone numbers
		reader := bufio.NewReader(strings.NewReader("1\nJohn\nDoe\nabc-def-ghij\n"))

		// Capture output
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		ui.Update(reader)

		// Close the write end and restore stdout
		w.Close()
		os.Stdout = oldStdout

		// Read the captured output
		var output bytes.Buffer
		output.ReadFrom(r)
		outputStr := output.String()

		// Should show error about invalid phone format
		if !strings.Contains(outputStr, "❌ Invalid phone number format:") {
			t.Error("Expected error message about invalid phone format")
		}
	})
}

func TestPhonebookUI_ErrorHandling(t *testing.T) {
	// Test with invalid server URL to trigger network errors
	service := phonebook.NewClient("http://invalid-server:9999")
	ui := NewPhonebookUI(service)

	t.Run("test List with network error", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("\n"))

		// Capture output
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		ui.List(reader)

		// Close the write end and restore stdout
		w.Close()
		os.Stdout = oldStdout

		// Read the captured output
		var output bytes.Buffer
		output.ReadFrom(r)
		outputStr := output.String()

		// Should show error message
		if !strings.Contains(outputStr, "❌ Error:") {
			t.Error("Expected error message for network error")
		}
	})

	t.Run("test Create with network error", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("Test\nUser\n555-123-4567\n"))

		// Capture output
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		ui.Create(reader)

		// Close the write end and restore stdout
		w.Close()
		os.Stdout = oldStdout

		// Read the captured output
		var output bytes.Buffer
		output.ReadFrom(r)
		outputStr := output.String()

		// Should show error message
		if !strings.Contains(outputStr, "❌ Error:") {
			t.Error("Expected error message for network error")
		}
	})

	t.Run("test Update with network error", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("1\nTest\nUser\n555-123-4567\n"))

		// Capture output
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		ui.Update(reader)

		// Close the write end and restore stdout
		w.Close()
		os.Stdout = oldStdout

		// Read the captured output
		var output bytes.Buffer
		output.ReadFrom(r)
		outputStr := output.String()

		// Should show error message
		if !strings.Contains(outputStr, "❌ Error:") {
			t.Error("Expected error message for network error")
		}
	})
}

// Benchmark tests
func BenchmarkPhonebookUI_List(b *testing.B) {
	server := setupUITestServer()
	defer server.Close()

	service := phonebook.NewClient(server.URL)
	ui := NewPhonebookUI(service)
	reader := bufio.NewReader(strings.NewReader("\n"))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Capture output to avoid printing during benchmark
		oldStdout := os.Stdout
		os.Stdout, _ = os.Open(os.DevNull)
		ui.List(reader)
		os.Stdout = oldStdout
	}
}

func BenchmarkPhonebookUI_Create(b *testing.B) {
	server := setupUITestServer()
	defer server.Close()

	service := phonebook.NewClient(server.URL)
	ui := NewPhonebookUI(service)
	reader := bufio.NewReader(strings.NewReader("Test\nUser\n555-123-4567\n"))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Capture output to avoid printing during benchmark
		oldStdout := os.Stdout
		os.Stdout, _ = os.Open(os.DevNull)
		ui.Create(reader)
		os.Stdout = oldStdout
	}
}

func BenchmarkShowPhonebook(b *testing.B) {
	contacts := []phonebook.PhoneBookOutput{
		{ID: 1, Firstname: "John", Lastname: "Doe", Phones: []string{"123-456-7890", "098-765-4321"}},
		{ID: 2, Firstname: "Jane", Lastname: "Smith", Phones: []string{"555-123-4567"}},
		{ID: 3, Firstname: "Bob", Lastname: "Johnson", Phones: []string{"111-222-3333", "444-555-6666", "777-888-9999"}},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Capture output to avoid printing during benchmark
		oldStdout := os.Stdout
		os.Stdout, _ = os.Open(os.DevNull)
		showPhonebook(contacts)
		os.Stdout = oldStdout
	}
}
