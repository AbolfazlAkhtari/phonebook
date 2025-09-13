package contact

import (
	"context"
	"gorm.io/gorm"
	"phonebook/internal/app/server"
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

func (r Repository) Create(ctx context.Context, contact *models.Contact) error {
	return r.db.WithContext(ctx).Create(contact).Error
}

func (r Repository) Update(ctx context.Context, contact *models.Contact) error {
	return r.db.WithContext(ctx).Model(&models.Contact{}).Updates(contact).Error
}

func (r Repository) List(ctx context.Context, input server.ListPhonebook) (contacts []models.Contact, err error) {
	query := r.db.WithContext(ctx).Model(models.Contact{}).Preload("Phones")

	if input.Firstname != "" {
		query.Where("firstname = %?%", input.Firstname)
	}

	if input.Lastname != "" {
		query.Where("lastname = %?%", input.Lastname)
	}

	if input.Phone != "" {
		query.Where("phones.phone = %?%", input.Phone)
	}

	result := query.Order("created_at desc").Find(&contacts)

	return contacts, result.Error
}
