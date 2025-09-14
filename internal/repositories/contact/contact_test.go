package contact

import (
	"context"
	"fmt"
	"phonebook/internal/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	// Auto-migrate the models
	err = db.AutoMigrate(&models.Contact{}, &models.Phone{})
	require.NoError(t, err)

	return db
}

// createTestContact creates a test contact with phones
func createTestContact(t *testing.T, db *gorm.DB, firstname, lastname string, phones []string) *models.Contact {
	contact := &models.Contact{
		Firstname: firstname,
		Lastname:  lastname,
		Phones:    make([]models.Phone, len(phones)),
	}

	for i, phone := range phones {
		contact.Phones[i] = models.Phone{
			Phone: phone,
		}
	}

	err := db.Create(contact).Error
	require.NoError(t, err)

	return contact
}

func TestFindAndLock(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("find and lock existing contact", func(t *testing.T) {
		// Create a test contact
		contact := createTestContact(t, db, "John", "Doe", []string{"123-456-7890"})

		// Test FindAndLock
		var foundContact models.Contact
		foundContact.ID = contact.ID
		err := FindAndLock(ctx, db, &foundContact)

		assert.NoError(t, err)
		assert.Equal(t, contact.ID, foundContact.ID)
		assert.Equal(t, "John", foundContact.Firstname)
		assert.Equal(t, "Doe", foundContact.Lastname)
	})

	t.Run("find and lock non-existent contact", func(t *testing.T) {
		var contact models.Contact
		contact.ID = 999
		err := FindAndLock(ctx, db, &contact)

		assert.Error(t, err)
		assert.Equal(t, gorm.ErrRecordNotFound, err)
	})

	t.Run("find and lock with zero ID", func(t *testing.T) {
		var contact models.Contact
		contact.ID = 0
		err := FindAndLock(ctx, db, &contact)

		assert.Error(t, err)
		assert.Equal(t, gorm.ErrRecordNotFound, err)
	})

	t.Run("find and lock with negative ID", func(t *testing.T) {
		var contact models.Contact
		contact.ID = -1
		err := FindAndLock(ctx, db, &contact)

		assert.Error(t, err)
		assert.Equal(t, gorm.ErrRecordNotFound, err)
	})
}

func TestCreate(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("create contact with phones", func(t *testing.T) {
		contact := &models.Contact{
			Firstname: "Alice",
			Lastname:  "Wonder",
			Phones: []models.Phone{
				{Phone: "555-123-4567"},
				{Phone: "555-987-6543"},
			},
		}

		err := Create(ctx, db, contact)

		assert.NoError(t, err)
		assert.NotZero(t, contact.ID)
		assert.Equal(t, "Alice", contact.Firstname)
		assert.Equal(t, "Wonder", contact.Lastname)
		assert.Len(t, contact.Phones, 2)
		assert.Equal(t, "555-123-4567", contact.Phones[0].Phone)
		assert.Equal(t, "555-987-6543", contact.Phones[1].Phone)
	})

	t.Run("create contact without phones", func(t *testing.T) {
		contact := &models.Contact{
			Firstname: "Bob",
			Lastname:  "Builder",
			Phones:    []models.Phone{},
		}

		err := Create(ctx, db, contact)

		assert.NoError(t, err)
		assert.NotZero(t, contact.ID)
		assert.Equal(t, "Bob", contact.Firstname)
		assert.Equal(t, "Builder", contact.Lastname)
		assert.Len(t, contact.Phones, 0)
	})

	t.Run("create contact with empty firstname", func(t *testing.T) {
		contact := &models.Contact{
			Firstname: "",
			Lastname:  "Test",
			Phones:    []models.Phone{},
		}

		err := Create(ctx, db, contact)

		// SQLite allows empty strings even with NOT NULL constraint
		assert.NoError(t, err)
		assert.NotZero(t, contact.ID)
		assert.Equal(t, "", contact.Firstname)
		assert.Equal(t, "Test", contact.Lastname)
	})

	t.Run("create contact with empty lastname", func(t *testing.T) {
		contact := &models.Contact{
			Firstname: "Test",
			Lastname:  "",
			Phones:    []models.Phone{},
		}

		err := Create(ctx, db, contact)

		// SQLite allows empty strings even with NOT NULL constraint
		assert.NoError(t, err)
		assert.NotZero(t, contact.ID)
		assert.Equal(t, "Test", contact.Firstname)
		assert.Equal(t, "", contact.Lastname)
	})

	t.Run("create contact with duplicate phone", func(t *testing.T) {
		// Create first contact
		contact1 := &models.Contact{
			Firstname: "First",
			Lastname:  "Contact",
			Phones: []models.Phone{
				{Phone: "999-111-2222"},
			},
		}
		err := Create(ctx, db, contact1)
		assert.NoError(t, err)

		// Try to create second contact with same phone
		contact2 := &models.Contact{
			Firstname: "Second",
			Lastname:  "Contact",
			Phones: []models.Phone{
				{Phone: "999-111-2222"},
			},
		}
		err = Create(ctx, db, contact2)

		// This should fail due to unique constraint on phone
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "UNIQUE constraint failed")
	})
}

func TestUpdate(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("update existing contact", func(t *testing.T) {
		// Create a test contact
		contact := createTestContact(t, db, "John", "Doe", []string{"123-456-7890"})

		// Update the contact
		contact.Firstname = "Johnny"
		contact.Lastname = "Doe-Updated"
		err := Update(ctx, db, contact)

		assert.NoError(t, err)

		// Verify the update
		var updatedContact models.Contact
		err = db.Preload("Phones").First(&updatedContact, contact.ID).Error
		assert.NoError(t, err)
		assert.Equal(t, "Johnny", updatedContact.Firstname)
		assert.Equal(t, "Doe-Updated", updatedContact.Lastname)
	})

	t.Run("update non-existent contact", func(t *testing.T) {
		contact := &models.Contact{
			ID:        999,
			Firstname: "Non",
			Lastname:  "Existent",
		}

		err := Update(ctx, db, contact)

		// Update should not error even if no rows are affected
		assert.NoError(t, err)
	})

	t.Run("update contact with zero ID", func(t *testing.T) {
		contact := &models.Contact{
			ID:        0,
			Firstname: "Zero",
			Lastname:  "ID",
		}

		err := Update(ctx, db, contact)

		// Update should not error even if no rows are affected
		assert.NoError(t, err)
	})

	t.Run("update contact with negative ID", func(t *testing.T) {
		contact := &models.Contact{
			ID:        -1,
			Firstname: "Negative",
			Lastname:  "ID",
		}

		err := Update(ctx, db, contact)

		// Update should not error even if no rows are affected
		assert.NoError(t, err)
	})

	t.Run("update contact with empty fields", func(t *testing.T) {
		// Create a test contact
		contact := createTestContact(t, db, "John", "Doe", []string{"888-999-0000"})

		// Update with empty fields
		contact.Firstname = ""
		contact.Lastname = ""
		err := Update(ctx, db, contact)

		// SQLite allows empty strings even with NOT NULL constraint
		assert.NoError(t, err)

		// Verify the update
		var updatedContact models.Contact
		err = db.Preload("Phones").First(&updatedContact, contact.ID).Error
		assert.NoError(t, err)
		assert.Equal(t, "", updatedContact.Firstname)
		assert.Equal(t, "", updatedContact.Lastname)
	})
}

func TestList(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// Create test data
	contact1 := createTestContact(t, db, "John", "Doe", []string{"123-456-7890", "098-765-4321"})
	contact2 := createTestContact(t, db, "Jane", "Smith", []string{"555-123-4567"})
	contact3 := createTestContact(t, db, "Bob", "Johnson", []string{"111-222-3333", "444-555-6666"})
	contact4 := createTestContact(t, db, "Alice", "Wonder", []string{"777-888-9999"})

	// Add some delay to ensure different created_at times
	time.Sleep(10 * time.Millisecond)

	t.Run("list all contacts", func(t *testing.T) {
		contacts, err := List(ctx, db, "")

		assert.NoError(t, err)
		assert.Len(t, contacts, 4)

		// Should be ordered by created_at desc
		assert.Equal(t, contact4.ID, contacts[0].ID) // Alice (most recent)
		assert.Equal(t, contact3.ID, contacts[1].ID) // Bob
		assert.Equal(t, contact2.ID, contacts[2].ID) // Jane
		assert.Equal(t, contact1.ID, contacts[3].ID) // John (oldest)
	})

	t.Run("search by firstname", func(t *testing.T) {
		contacts, err := List(ctx, db, "John")

		assert.NoError(t, err)
		assert.Len(t, contacts, 2) // Should find both "John Doe" and "Bob Johnson"

		// Verify we found both contacts
		names := make(map[string]bool)
		for _, contact := range contacts {
			names[contact.Firstname+" "+contact.Lastname] = true
		}
		assert.True(t, names["John Doe"])
		assert.True(t, names["Bob Johnson"])
	})

	t.Run("search by lastname", func(t *testing.T) {
		contacts, err := List(ctx, db, "Smith")

		assert.NoError(t, err)
		assert.Len(t, contacts, 1)
		if len(contacts) > 0 {
			assert.Equal(t, "Jane", contacts[0].Firstname)
			assert.Equal(t, "Smith", contacts[0].Lastname)
		}
	})

	t.Run("search by phone number", func(t *testing.T) {
		contacts, err := List(ctx, db, "555-123-4567")

		assert.NoError(t, err)
		assert.Len(t, contacts, 1)
		if len(contacts) > 0 {
			assert.Equal(t, "Jane", contacts[0].Firstname)
			assert.Equal(t, "Smith", contacts[0].Lastname)
		}
	})

	t.Run("search with partial match", func(t *testing.T) {
		contacts, err := List(ctx, db, "ohn")

		assert.NoError(t, err)
		assert.Len(t, contacts, 2) // John and Johnson both contain "ohn"

		// Verify we found both contacts
		names := make(map[string]bool)
		for _, contact := range contacts {
			names[contact.Firstname+" "+contact.Lastname] = true
		}
		assert.True(t, names["John Doe"])
		assert.True(t, names["Bob Johnson"])
	})

	t.Run("search with case insensitive", func(t *testing.T) {
		contacts, err := List(ctx, db, "JOHN")

		assert.NoError(t, err)
		assert.Len(t, contacts, 2) // Should find both "John Doe" and "Bob Johnson"

		// Verify we found both contacts
		names := make(map[string]bool)
		for _, contact := range contacts {
			names[contact.Firstname+" "+contact.Lastname] = true
		}
		assert.True(t, names["John Doe"])
		assert.True(t, names["Bob Johnson"])
	})

	t.Run("search with no results", func(t *testing.T) {
		contacts, err := List(ctx, db, "NonExistent")

		assert.NoError(t, err)
		assert.Len(t, contacts, 0)
	})

	t.Run("search with empty string", func(t *testing.T) {
		contacts, err := List(ctx, db, "")

		assert.NoError(t, err)
		assert.Len(t, contacts, 4)
	})

	t.Run("search with whitespace", func(t *testing.T) {
		contacts, err := List(ctx, db, "  John  ")

		assert.NoError(t, err)
		assert.Len(t, contacts, 2) // Should find both "John Doe" and "Bob Johnson"

		// Verify we found both contacts
		names := make(map[string]bool)
		for _, contact := range contacts {
			names[contact.Firstname+" "+contact.Lastname] = true
		}
		assert.True(t, names["John Doe"])
		assert.True(t, names["Bob Johnson"])
	})

	t.Run("verify phones are preloaded", func(t *testing.T) {
		contacts, err := List(ctx, db, "John")

		assert.NoError(t, err)
		assert.Len(t, contacts, 2) // Should find both "John Doe" and "Bob Johnson"

		// Find John Doe specifically and verify his phones
		var johnDoe *models.Contact
		for i := range contacts {
			if contacts[i].Firstname == "John" && contacts[i].Lastname == "Doe" {
				johnDoe = &contacts[i]
				break
			}
		}
		require.NotNil(t, johnDoe, "John Doe should be found")
		assert.Len(t, johnDoe.Phones, 2)
		assert.Equal(t, "123-456-7890", johnDoe.Phones[0].Phone)
		assert.Equal(t, "098-765-4321", johnDoe.Phones[1].Phone)
	})
}

func TestShow(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("show existing contact", func(t *testing.T) {
		// Create a test contact
		contact := createTestContact(t, db, "John", "Doe", []string{"123-456-7890", "098-765-4321"})

		// Test Show
		foundContact, err := Show(ctx, db, contact.ID)

		assert.NoError(t, err)
		assert.Equal(t, contact.ID, foundContact.ID)
		assert.Equal(t, "John", foundContact.Firstname)
		assert.Equal(t, "Doe", foundContact.Lastname)
		assert.Len(t, foundContact.Phones, 2)
		assert.Equal(t, "123-456-7890", foundContact.Phones[0].Phone)
		assert.Equal(t, "098-765-4321", foundContact.Phones[1].Phone)
	})

	t.Run("show contact without phones", func(t *testing.T) {
		// Create a contact without phones
		contact := &models.Contact{
			Firstname: "No",
			Lastname:  "Phones",
			Phones:    []models.Phone{},
		}
		err := db.Create(contact).Error
		require.NoError(t, err)

		// Test Show
		foundContact, err := Show(ctx, db, contact.ID)

		assert.NoError(t, err)
		assert.Equal(t, contact.ID, foundContact.ID)
		assert.Equal(t, "No", foundContact.Firstname)
		assert.Equal(t, "Phones", foundContact.Lastname)
		assert.Len(t, foundContact.Phones, 0)
	})

	t.Run("show non-existent contact", func(t *testing.T) {
		contact, err := Show(ctx, db, 999)

		assert.NoError(t, err) // GORM Find doesn't return error for no results
		assert.Zero(t, contact.ID)
		assert.Empty(t, contact.Firstname)
		assert.Empty(t, contact.Lastname)
	})

	t.Run("show contact with zero ID", func(t *testing.T) {
		contact, err := Show(ctx, db, 0)

		assert.NoError(t, err)
		assert.Zero(t, contact.ID)
		assert.Empty(t, contact.Firstname)
		assert.Empty(t, contact.Lastname)
	})

	t.Run("show contact with negative ID", func(t *testing.T) {
		contact, err := Show(ctx, db, -1)

		assert.NoError(t, err)
		assert.Zero(t, contact.ID)
		assert.Empty(t, contact.Firstname)
		assert.Empty(t, contact.Lastname)
	})

	t.Run("verify phones are preloaded", func(t *testing.T) {
		// Create a contact with multiple phones
		contact := createTestContact(t, db, "Multi", "Phone", []string{"111-222-3333", "444-555-6666", "777-888-9999"})

		foundContact, err := Show(ctx, db, contact.ID)

		assert.NoError(t, err)
		assert.Len(t, foundContact.Phones, 3)
		assert.Equal(t, "111-222-3333", foundContact.Phones[0].Phone)
		assert.Equal(t, "444-555-6666", foundContact.Phones[1].Phone)
		assert.Equal(t, "777-888-9999", foundContact.Phones[2].Phone)
	})
}

func TestContactRepository_EdgeCases(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("test with nil context", func(t *testing.T) {
		contact := &models.Contact{
			Firstname: "Test",
			Lastname:  "Context",
		}

		// This should still work as GORM handles nil context
		err := Create(nil, db, contact)
		assert.NoError(t, err)
	})

	t.Run("test with very long names", func(t *testing.T) {
		longName := "ThisIsAVeryLongNameThatExceedsTheFiftyCharacterLimitForTheDatabaseField"
		contact := &models.Contact{
			Firstname: longName,
			Lastname:  "Test",
		}

		err := Create(ctx, db, contact)
		// SQLite may not enforce size constraints as strictly as PostgreSQL
		// So we'll just verify it either succeeds or fails gracefully
		if err != nil {
			assert.Contains(t, err.Error(), "too long")
		} else {
			// If it succeeds, verify the data was stored
			assert.NotZero(t, contact.ID)
		}
	})

	t.Run("test with special characters in names", func(t *testing.T) {
		contact := &models.Contact{
			Firstname: "José",
			Lastname:  "García-López",
		}

		err := Create(ctx, db, contact)
		assert.NoError(t, err)
		assert.Equal(t, "José", contact.Firstname)
		assert.Equal(t, "García-López", contact.Lastname)
	})

	t.Run("test with special characters in phone", func(t *testing.T) {
		contact := &models.Contact{
			Firstname: "Test",
			Lastname:  "Phone",
			Phones: []models.Phone{
				{Phone: "+1-234-567-8900"},
				{Phone: "123.456.7890"},
			},
		}

		err := Create(ctx, db, contact)
		assert.NoError(t, err)
		assert.Len(t, contact.Phones, 2)
	})
}

func TestContactRepository_Performance(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("create many contacts", func(t *testing.T) {
		start := time.Now()

		for i := 0; i < 100; i++ {
			contact := &models.Contact{
				Firstname: fmt.Sprintf("User%d", i),
				Lastname:  "Test",
				Phones: []models.Phone{
					{Phone: fmt.Sprintf("777-%03d-0000", i)},
				},
			}
			err := Create(ctx, db, contact)
			assert.NoError(t, err)
		}

		duration := time.Since(start)
		t.Logf("Created 100 contacts in %v", duration)
		assert.True(t, duration < 5*time.Second, "Creating 100 contacts took too long: %v", duration)
	})

	t.Run("search performance", func(t *testing.T) {
		// Create test data
		for i := 0; i < 50; i++ {
			contact := &models.Contact{
				Firstname: fmt.Sprintf("Search%d", i),
				Lastname:  "Test",
				Phones: []models.Phone{
					{Phone: fmt.Sprintf("888-%03d-0000", i)},
				},
			}
			err := Create(ctx, db, contact)
			require.NoError(t, err)
		}

		start := time.Now()

		// Perform multiple searches
		for i := 0; i < 10; i++ {
			contacts, err := List(ctx, db, "Search")
			assert.NoError(t, err)
			assert.Len(t, contacts, 50)
		}

		duration := time.Since(start)
		t.Logf("Performed 10 searches in %v", duration)
		assert.True(t, duration < 2*time.Second, "Searching took too long: %v", duration)
	})
}
