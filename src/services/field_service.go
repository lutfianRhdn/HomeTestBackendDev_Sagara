package services

import (
	"errors"

	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/repositories"

	"gorm.io/gorm"
)

// FieldService handles business logic for fields
type FieldService interface {
	CreateField(req *models.FieldRequest) (*models.Field, error)
	GetFieldByID(id uint) (*models.Field, error)
	GetAllFields() ([]models.Field, error)
	UpdateField(id uint, req *models.FieldRequest) (*models.Field, error)
	DeleteField(id uint) error
}

type fieldService struct {
	repo repositories.FieldRepository
}

// NewFieldService creates a new field service
func NewFieldService(repo repositories.FieldRepository) FieldService {
	return &fieldService{repo: repo}
}

func (s *fieldService) CreateField(req *models.FieldRequest) (*models.Field, error) {
	field := &models.Field{
		Name:         req.Name,
		PricePerHour: req.PricePerHour,
		Location:     req.Location,
	}

	if err := s.repo.Create(field); err != nil {
		return nil, err
	}

	return field, nil
}

func (s *fieldService) GetFieldByID(id uint) (*models.Field, error) {
	field, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("field not found")
		}
		return nil, err
	}
	return field, nil
}

func (s *fieldService) GetAllFields() ([]models.Field, error) {
	return s.repo.GetAll()
}

func (s *fieldService) UpdateField(id uint, req *models.FieldRequest) (*models.Field, error) {
	field, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("field not found")
		}
		return nil, err
	}

	field.Name = req.Name
	field.PricePerHour = req.PricePerHour
	field.Location = req.Location

	if err := s.repo.Update(field); err != nil {
		return nil, err
	}

	return field, nil
}

func (s *fieldService) DeleteField(id uint) error {
	field, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("field not found")
		}
		return err
	}

	return s.repo.Delete(field.ID)
}
