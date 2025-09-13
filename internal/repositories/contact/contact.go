package contact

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

func (r Repository) Create(ctx context.Context, contact *models.Contact) error {
	return r.db.WithContext(ctx).Create(contact).Error
}

func (r Repository) Update(ctx context.Context, id int, contact models.Contact) error {
	return r.db.WithContext(ctx).Model(&models.Contact{}).Where("id = ?", id).Updates(contact).Error
}

func (r Repository) PaginatedList(ctx context.Context) (contacts []models.Contact, err error) {
	query := r.db.WithContext(ctx).Model(models.Contact{})

	result := query.Order("created_at desc").Find(&contacts)

	return contacts, result.Error
}
