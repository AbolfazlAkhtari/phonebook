package contact

import (
	"context"
	"phonebook/internal/models"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func FindAndLock(ctx context.Context, db *gorm.DB, contact *models.Contact) error {
	return db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE", Options: "NOWAIT"}).First(&contact, contact.ID).Error
}

func Create(ctx context.Context, db *gorm.DB, contact *models.Contact) error {
	return db.WithContext(ctx).Create(contact).Error
}

func Update(ctx context.Context, db *gorm.DB, contact *models.Contact) error {
	return db.WithContext(ctx).Where("id = ?", contact.ID).Model(&models.Contact{}).Select("*").Updates(contact).Error
}

func List(ctx context.Context, db *gorm.DB, needle string) (contacts []models.Contact, err error) {
	query := db.WithContext(ctx).Model(models.Contact{}).Preload("Phones")

	if needle != "" {
		// Trim whitespace from search term
		needle = strings.TrimSpace(needle)
		searchNeedle := "%" + needle + "%"

		query = query.Where(`
			LOWER(contacts.firstname) LIKE LOWER(?) OR 
			LOWER(contacts.lastname) LIKE LOWER(?) OR 
			EXISTS (
				SELECT 1 FROM phones 
				WHERE phones.contact_id = contacts.id 
				AND phones.phone LIKE ?
			)`,
			searchNeedle, searchNeedle, searchNeedle,
		)
	}

	result := query.Order("created_at desc").Find(&contacts)

	return contacts, result.Error
}

func Show(ctx context.Context, db *gorm.DB, id int) (contact models.Contact, err error) {
	result := db.WithContext(ctx).
		Model(models.Contact{}).
		Preload("Phones").
		Where("id = ?", id).
		Find(&contact)

	return contact, result.Error
}
