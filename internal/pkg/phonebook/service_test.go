package phonebook

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Test server setup
func setupTestServer() *httptest.Server {
	mux := http.NewServeMux()

	// Mock data
	mockContacts := []PhoneBookOutput{
		{ID: 1, Firstname: "John", Lastname: "Doe", Phones: []string{"123-456-7890", "098-765-4321"}},
		{ID: 2, Firstname: "Jane", Lastname: "Smith", Phones: []string{"555-123-4567"}},
		{ID: 3, Firstname: "Bob", Lastname: "Johnson", Phones: []string{"111-222-3333", "444-555-6666", "777-888-9999"}},
	}

	// List endpoint
	mux.HandleFunc("/phonebook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Handle List request
			needle := r.URL.Query().Get("needle")

			var filteredContacts []PhoneBookOutput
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

			response := APIResponse[[]PhoneBookOutput]{
				Code:    200,
				Message: "Success",
				Data:    filteredContacts,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		} else if r.Method == http.MethodPost {
			// Handle Create request
			var payload StorePhonebook
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				response := APIResponse[PhoneBookOutput]{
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
				response := APIResponse[PhoneBookOutput]{
					Code:    400,
					Message: "Missing required fields",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Simulate creating a new contact
			newContact := PhoneBookOutput{
				ID:        len(mockContacts) + 1,
				Firstname: payload.Firstname,
				Lastname:  payload.Lastname,
				Phones:    payload.Phones,
			}

			response := APIResponse[PhoneBookOutput]{
				Code:    201,
				Message: "Contact created successfully",
				Data:    newContact,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(response)
		} else if r.Method == http.MethodPut {
			// Handle Update request
			var payload UpdatePhonebook
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				response := APIResponse[PhoneBookOutput]{
					Code:    400,
					Message: "Invalid JSON payload",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Find the contact to update
			var foundContact *PhoneBookOutput
			for _, contact := range mockContacts {
				if contact.ID == payload.ContactID {
					foundContact = &contact
					break
				}
			}

			if foundContact == nil {
				response := APIResponse[PhoneBookOutput]{
					Code:    404,
					Message: "Contact not found",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Update the contact
			updatedContact := PhoneBookOutput{
				ID:        payload.ContactID,
				Firstname: payload.Firstname,
				Lastname:  payload.Lastname,
				Phones:    payload.Phones,
			}

			response := APIResponse[PhoneBookOutput]{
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
				response := APIResponse[PhoneBookOutput]{
					Code:    400,
					Message: "Invalid contact ID",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(response)
				return
			}

			// Find the contact
			var foundContact *PhoneBookOutput
			for _, contact := range mockContacts {
				if contact.ID == contactID {
					foundContact = &contact
					break
				}
			}

			if foundContact == nil {
				response := APIResponse[PhoneBookOutput]{
					Code:    404,
					Message: "Contact not found",
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(response)
				return
			}

			response := APIResponse[PhoneBookOutput]{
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

func TestNewClient(t *testing.T) {
	tests := []struct {
		name      string
		serverURL string
	}{
		{
			name:      "create client with valid URL",
			serverURL: "http://localhost:8080",
		},
		{
			name:      "create client with HTTPS URL",
			serverURL: "https://api.example.com",
		},
		{
			name:      "create client with empty URL",
			serverURL: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(tt.serverURL)

			if client == nil {
				t.Fatal("Expected client to be created, got nil")
			}

			if client.serverURL != tt.serverURL {
				t.Errorf("Expected serverURL to be '%s', got '%s'", tt.serverURL, client.serverURL)
			}

			if client.client == nil {
				t.Error("Expected http.Client to be initialized, got nil")
			}
		})
	}
}

func TestClient_List(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)

	tests := []struct {
		name          string
		needle        string
		expectedCount int
		expectedError bool
		expectedFirst string
	}{
		{
			name:          "list all contacts with empty needle",
			needle:        "",
			expectedCount: 3,
			expectedError: false,
			expectedFirst: "John",
		},
		{
			name:          "search contacts by first name",
			needle:        "John",
			expectedCount: 2,
			expectedError: false,
			expectedFirst: "John",
		},
		{
			name:          "search contacts by last name",
			needle:        "Smith",
			expectedCount: 1,
			expectedError: false,
			expectedFirst: "Jane",
		},
		{
			name:          "search contacts with no matches",
			needle:        "NonExistent",
			expectedCount: 0,
			expectedError: false,
		},
		{
			name:          "search contacts case insensitive",
			needle:        "jane",
			expectedCount: 1,
			expectedError: false,
			expectedFirst: "Jane",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contacts, err := client.List(tt.needle)

			if tt.expectedError {
				if err == nil {
					t.Errorf("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if len(contacts) != tt.expectedCount {
				t.Errorf("Expected %d contacts, got %d", tt.expectedCount, len(contacts))
			}

			if tt.expectedFirst != "" && len(contacts) > 0 {
				if contacts[0].Firstname != tt.expectedFirst {
					t.Errorf("Expected first contact to be '%s', got '%s'", tt.expectedFirst, contacts[0].Firstname)
				}
			}
		})
	}
}

func TestClient_Show(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)

	tests := []struct {
		name          string
		contactID     int
		expectedError bool
		expectedName  string
	}{
		{
			name:          "show existing contact",
			contactID:     1,
			expectedError: false,
			expectedName:  "John",
		},
		{
			name:          "show another existing contact",
			contactID:     2,
			expectedError: false,
			expectedName:  "Jane",
		},
		{
			name:          "show non-existent contact",
			contactID:     999,
			expectedError: true,
		},
		{
			name:          "show contact with invalid ID",
			contactID:     0,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contact, err := client.Show(tt.contactID)

			if tt.expectedError {
				if err == nil {
					t.Errorf("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if contact.Firstname != tt.expectedName {
				t.Errorf("Expected contact name to be '%s', got '%s'", tt.expectedName, contact.Firstname)
			}

			if contact.ID != tt.contactID {
				t.Errorf("Expected contact ID to be %d, got %d", tt.contactID, contact.ID)
			}
		})
	}
}

func TestClient_Create(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)

	tests := []struct {
		name          string
		payload       StorePhonebook
		expectedError bool
		expectedName  string
	}{
		{
			name: "create valid contact",
			payload: StorePhonebook{
				Firstname: "Alice",
				Lastname:  "Wonder",
				Phones:    []string{"555-123-4567", "555-987-6543"},
			},
			expectedError: false,
			expectedName:  "Alice",
		},
		{
			name: "create contact with single phone",
			payload: StorePhonebook{
				Firstname: "Bob",
				Lastname:  "Builder",
				Phones:    []string{"555-111-2222"},
			},
			expectedError: false,
			expectedName:  "Bob",
		},
		{
			name: "create contact with empty firstname",
			payload: StorePhonebook{
				Firstname: "",
				Lastname:  "Test",
				Phones:    []string{"555-123-4567"},
			},
			expectedError: true,
		},
		{
			name: "create contact with empty lastname",
			payload: StorePhonebook{
				Firstname: "Test",
				Lastname:  "",
				Phones:    []string{"555-123-4567"},
			},
			expectedError: true,
		},
		{
			name: "create contact with empty phones",
			payload: StorePhonebook{
				Firstname: "Test",
				Lastname:  "User",
				Phones:    []string{},
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contact, err := client.Create(tt.payload)

			if tt.expectedError {
				if err == nil {
					t.Errorf("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if contact.Firstname != tt.expectedName {
				t.Errorf("Expected contact name to be '%s', got '%s'", tt.expectedName, contact.Firstname)
			}

			if contact.Lastname != tt.payload.Lastname {
				t.Errorf("Expected lastname to be '%s', got '%s'", tt.payload.Lastname, contact.Lastname)
			}

			if len(contact.Phones) != len(tt.payload.Phones) {
				t.Errorf("Expected %d phones, got %d", len(tt.payload.Phones), len(contact.Phones))
			}
		})
	}
}

func TestClient_Update(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)

	tests := []struct {
		name          string
		payload       UpdatePhonebook
		expectedError bool
		expectedName  string
	}{
		{
			name: "update existing contact",
			payload: UpdatePhonebook{
				ContactID: 1,
				Firstname: "Johnny",
				Lastname:  "Doe",
				Phones:    []string{"999-888-7777"},
			},
			expectedError: false,
			expectedName:  "Johnny",
		},
		{
			name: "update contact with multiple phones",
			payload: UpdatePhonebook{
				ContactID: 2,
				Firstname: "Jane",
				Lastname:  "Smith-Wilson",
				Phones:    []string{"555-123-4567", "555-987-6543", "555-555-5555"},
			},
			expectedError: false,
			expectedName:  "Jane",
		},
		{
			name: "update non-existent contact",
			payload: UpdatePhonebook{
				ContactID: 999,
				Firstname: "Test",
				Lastname:  "User",
				Phones:    []string{"555-123-4567"},
			},
			expectedError: true,
		},
		{
			name: "update contact with empty firstname",
			payload: UpdatePhonebook{
				ContactID: 1,
				Firstname: "",
				Lastname:  "Doe",
				Phones:    []string{"555-123-4567"},
			},
			expectedError: false, // Server doesn't validate this in our mock
			expectedName:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contact, err := client.Update(tt.payload)

			if tt.expectedError {
				if err == nil {
					t.Errorf("Expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if contact.Firstname != tt.expectedName {
				t.Errorf("Expected contact name to be '%s', got '%s'", tt.expectedName, contact.Firstname)
			}

			if contact.ID != tt.payload.ContactID {
				t.Errorf("Expected contact ID to be %d, got %d", tt.payload.ContactID, contact.ID)
			}
		})
	}
}

func TestClient_ErrorHandling(t *testing.T) {
	t.Run("client with invalid server URL", func(t *testing.T) {
		client := NewClient("http://invalid-server:9999")

		// Test List with invalid server
		_, err := client.List("")
		if err == nil {
			t.Error("Expected error for invalid server, got nil")
		}

		// Test Show with invalid server
		_, err = client.Show(1)
		if err == nil {
			t.Error("Expected error for invalid server, got nil")
		}

		// Test Create with invalid server
		_, err = client.Create(StorePhonebook{
			Firstname: "Test",
			Lastname:  "User",
			Phones:    []string{"555-123-4567"},
		})
		if err == nil {
			t.Error("Expected error for invalid server, got nil")
		}

		// Test Update with invalid server
		_, err = client.Update(UpdatePhonebook{
			ContactID: 1,
			Firstname: "Test",
			Lastname:  "User",
			Phones:    []string{"555-123-4567"},
		})
		if err == nil {
			t.Error("Expected error for invalid server, got nil")
		}
	})

	t.Run("server returning invalid JSON", func(t *testing.T) {
		// Create a server that returns invalid JSON
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("invalid json"))
		}))
		defer server.Close()

		client := NewClient(server.URL)

		// Test List with invalid JSON
		_, err := client.List("")
		if err == nil {
			t.Error("Expected error for invalid JSON, got nil")
		}

		// Test Show with invalid JSON
		_, err = client.Show(1)
		if err == nil {
			t.Error("Expected error for invalid JSON, got nil")
		}
	})

	t.Run("server returning error status codes", func(t *testing.T) {
		// Create a server that returns error status codes
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			response := APIResponse[PhoneBookOutput]{
				Code:    500,
				Message: "Internal Server Error",
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		client := NewClient(server.URL)

		// Test List with server error
		_, err := client.List("")
		if err == nil {
			t.Error("Expected error for server error, got nil")
		}
	})
}

func TestClient_HTTPMethods(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)

	t.Run("verify HTTP methods are used correctly", func(t *testing.T) {
		// Test that List uses GET
		_, err := client.List("")
		if err != nil {
			t.Errorf("List failed: %v", err)
		}

		// Test that Show uses GET
		_, err = client.Show(1)
		if err != nil {
			t.Errorf("Show failed: %v", err)
		}

		// Test that Create uses POST
		_, err = client.Create(StorePhonebook{
			Firstname: "Test",
			Lastname:  "User",
			Phones:    []string{"555-123-4567"},
		})
		if err != nil {
			t.Errorf("Create failed: %v", err)
		}

		// Test that Update uses PUT
		_, err = client.Update(UpdatePhonebook{
			ContactID: 1,
			Firstname: "Updated",
			Lastname:  "User",
			Phones:    []string{"555-123-4567"},
		})
		if err != nil {
			t.Errorf("Update failed: %v", err)
		}
	})
}

// Benchmark tests
func BenchmarkClient_List(b *testing.B) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.List("")
	}
}

func BenchmarkClient_Show(b *testing.B) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.Show(1)
	}
}

func BenchmarkClient_Create(b *testing.B) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)
	payload := StorePhonebook{
		Firstname: "Benchmark",
		Lastname:  "Test",
		Phones:    []string{"555-123-4567"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.Create(payload)
	}
}

func BenchmarkClient_Update(b *testing.B) {
	server := setupTestServer()
	defer server.Close()

	client := NewClient(server.URL)
	payload := UpdatePhonebook{
		ContactID: 1,
		Firstname: "Updated",
		Lastname:  "Test",
		Phones:    []string{"555-123-4567"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.Update(payload)
	}
}
