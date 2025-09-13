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

func (r Repository) FindByNumbers(ctx context.Context, number []string) (phones []models.Phone, err error) {
	query := r.db.WithContext(ctx).Model(models.Phone{})
	query.Where("phone in (?)", number)

	result := query.Find(&phones)

	return phones, result.Error
}
