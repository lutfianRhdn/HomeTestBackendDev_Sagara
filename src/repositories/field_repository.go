package repositories

import (
	"HomeTestBackendDev_Sagara/src/models"

	"gorm.io/gorm"
)

// FieldRepository handles database operations for fields
type FieldRepository interface {
	Create(field *models.Field) error
	FindByID(id uint) (*models.Field, error)
	GetAll() ([]models.Field, error)
	Update(field *models.Field) error
	Delete(id uint) error
}

type fieldRepository struct {
	db *gorm.DB
}

// NewFieldRepository creates a new field repository
func NewFieldRepository(db *gorm.DB) FieldRepository {
	return &fieldRepository{db: db}
}

func (r *fieldRepository) Create(field *models.Field) error {
	return r.db.Create(field).Error
}

func (r *fieldRepository) FindByID(id uint) (*models.Field, error) {
	var field models.Field
	err := r.db.First(&field, id).Error
	if err != nil {
		return nil, err
	}
	return &field, nil
}

func (r *fieldRepository) GetAll() ([]models.Field, error) {
	var fields []models.Field
	err := r.db.Find(&fields).Error
	return fields, err
}

func (r *fieldRepository) Update(field *models.Field) error {
	return r.db.Save(field).Error
}

func (r *fieldRepository) Delete(id uint) error {
	return r.db.Delete(&models.Field{}, id).Error
}
