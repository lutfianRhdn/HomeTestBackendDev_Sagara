package services

import (
	"errors"

	"HomeTestBackendDev_Sagara/src/middleware"
	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/repositories"

	"gorm.io/gorm"
)

// UserService handles business logic for users
type UserService interface {
	Register(req *models.RegisterRequest) (*models.User, error)
	Login(req *models.LoginRequest) (*models.LoginResponse, error)
	GetUserByID(id uint) (*models.User, error)
	GetAllUsers() ([]models.User, error)
	UpdateUser(id uint, user *models.User) error
	DeleteUser(id uint) error
}

type userService struct {
	repo     repositories.UserRepository
	roleRepo repositories.RoleRepository
}

// NewUserService creates a new user service
func NewUserService(repo repositories.UserRepository, roleRepo repositories.RoleRepository) UserService {
	return &userService{
		repo:     repo,
		roleRepo: roleRepo,
	}
}

// Register registers a new user
func (s *userService) Register(req *models.RegisterRequest) (*models.User, error) {
	existingUser, _ := s.repo.FindByEmail(req.Email)
	if existingUser != nil {
		return nil, errors.New("email already registered")
	}

	existingUser, _ = s.repo.FindByUsername(req.Username)
	if existingUser != nil {
		return nil, errors.New("username already taken")
	}

	// Get default user role
	userRole, err := s.roleRepo.FindByName(models.RoleUser)
	if err != nil {
		return nil, errors.New("default role not found")
	}

	user := &models.User{
		RoleID:   userRole.ID,
		Email:    req.Email,
		Username: req.Username,
		FullName: req.FullName,
		IsActive: true,
	}

	if err := user.HashPassword(req.Password); err != nil {
		return nil, err
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a user and returns a JWT token
func (s *userService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	// Validate account status
	if !user.IsActive {
		return nil, errors.New("account is inactive")
	}

	// Verify password
	if err := user.CheckPassword(req.Password); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, err := middleware.GenerateToken(user.ID, user.Email, user.Username)
	if err != nil {
		return nil, err
	}

	return &models.LoginResponse{
		Token: token,
		User:  user,
	}, nil
}

// GetUserByID retrieves a user by ID
func (s *userService) GetUserByID(id uint) (*models.User, error) {
	return s.repo.FindByID(id)
}

// GetAllUsers retrieves all users
func (s *userService) GetAllUsers() ([]models.User, error) {
	return s.repo.GetAll()
}

// UpdateUser updates a user
func (s *userService) UpdateUser(id uint, user *models.User) error {
	existingUser, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Update fields
	existingUser.FullName = user.FullName
	existingUser.IsActive = user.IsActive

	return s.repo.Update(existingUser)
}

// DeleteUser deletes a user
func (s *userService) DeleteUser(id uint) error {
	return s.repo.Delete(id)
}
