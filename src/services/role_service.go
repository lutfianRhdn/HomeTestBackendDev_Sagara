package services

import (
	"errors"

	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/repositories"
)

// RoleService handles business logic for roles
type RoleService interface {
	GetAllRoles() ([]models.Role, error)
	GetRoleByID(id uint) (*models.Role, error)
	GetRoleByName(name string) (*models.Role, error)
}

type roleService struct {
	repo repositories.RoleRepository
}

// NewRoleService creates a new role service
func NewRoleService(repo repositories.RoleRepository) RoleService {
	return &roleService{repo: repo}
}

func (s *roleService) GetAllRoles() ([]models.Role, error) {
	return s.repo.GetAll()
}

func (s *roleService) GetRoleByID(id uint) (*models.Role, error) {
	role, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("role not found")
	}
	return role, nil
}

func (s *roleService) GetRoleByName(name string) (*models.Role, error) {
	role, err := s.repo.FindByName(name)
	if err != nil {
		return nil, errors.New("role not found")
	}
	return role, nil
}
