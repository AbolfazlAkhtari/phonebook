package phone

import (
	"context"
	"phonebook/internal/models"

	"gorm.io/gorm"
)

func FindByNumbers(ctx context.Context, db *gorm.DB, number []string, excludeContactID int) (phones []models.Phone, err error) {
	query := db.WithContext(ctx).Model(models.Phone{})
	query.Where("phone in (?)", number)

	query.Where("contact_id != ?", excludeContactID)

	result := query.Find(&phones)

	return phones, result.Error
}

func CreatePhoneIfNotExists(ctx context.Context, db *gorm.DB, contactID int, number string) error {
	phone := models.Phone{
		ContactID: contactID,
		Phone:     number,
	}

	return db.WithContext(ctx).
		Where("contact_id = ? AND phone = ?", contactID, number).
		FirstOrCreate(&phone).Error
}

// SyncPhones delete all phones for this contact NOT in the numbers slice
func SyncPhones(ctx context.Context, db *gorm.DB, contactID int, numbers []string) error {
	if err := db.WithContext(ctx).
		Where("contact_id = ? AND phone NOT IN ?", contactID, numbers).
		Delete(&models.Phone{}).Error; err != nil {
		return err
	}

	return nil
}
