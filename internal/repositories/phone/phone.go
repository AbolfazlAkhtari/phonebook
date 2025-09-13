package phone

import (
	"context"
	"gorm.io/gorm"
	"phonebook/internal/models"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return Repository{
		db: db,
	}
}

func (r Repository) FindByNumbers(ctx context.Context, number []string, excludeContactID int) (phones []models.Phone, err error) {
	query := r.db.WithContext(ctx).Model(models.Phone{})
	query.Where("phone in (?)", number)

	query.Where("contact_id != ?", excludeContactID)

	result := query.Find(&phones)

	return phones, result.Error
}
