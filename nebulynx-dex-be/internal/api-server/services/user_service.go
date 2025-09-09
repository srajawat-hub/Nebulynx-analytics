package api_services

import (
	"errors"
	"nebulynx-dex-be/internal/shared/models"
	"nebulynx-dex-be/internal/shared/repositories"
	"nebulynx-dex-be/pkg/logger"
	"time"
)

type UserService struct {
	userRepo *repositories.UserRepository
	logger   *logger.Logger
}

func NewUserService(userRepo *repositories.UserRepository, logger *logger.Logger) *UserService {
	return &UserService{
		userRepo: userRepo,
		logger:   logger,
	}
}

func (s *UserService) GetAllUsers() ([]models.UserResponse, error) {
	users, err := s.userRepo.FindAll()
	if err != nil {
		s.logger.Error("Failed to get all users", "error", err)
		return nil, err
	}

	var userResponses []models.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, models.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Name:      user.Name,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		})
	}

	return userResponses, nil
}

func (s *UserService) GetUserByID(id int) (*models.UserResponse, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		s.logger.Error("Failed to get user by ID", "error", err, "user_id", id)
		return nil, err
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (s *UserService) CreateUser(req models.CreateUserRequest) (*models.UserResponse, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err == nil && existingUser != nil {
		s.logger.Error("User already exists", "email", req.Email)
		return nil, errors.New("user with this email already exists")
	}

	user := &models.User{
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	createdUser, err := s.userRepo.Create(user)
	if err != nil {
		s.logger.Error("Failed to create user", "error", err, "email", req.Email)
		return nil, err
	}

	s.logger.Info("User created successfully", "user_id", createdUser.ID, "email", req.Email)

	return &models.UserResponse{
		ID:        createdUser.ID,
		Email:     createdUser.Email,
		Name:      createdUser.Name,
		CreatedAt: createdUser.CreatedAt,
		UpdatedAt: createdUser.UpdatedAt,
	}, nil
}

func (s *UserService) UpdateUser(id int, req models.CreateUserRequest) (*models.UserResponse, error) {
	// Check if user exists
	_, err := s.userRepo.FindByID(id)
	if err != nil {
		s.logger.Error("User not found", "error", err, "user_id", id)
		return nil, errors.New("user not found")
	}

	user := &models.User{
		Email:     req.Email,
		Name:      req.Name,
		UpdatedAt: time.Now(),
	}

	updatedUser, err := s.userRepo.Update(id, user)
	if err != nil {
		s.logger.Error("Failed to update user", "error", err, "user_id", id)
		return nil, err
	}

	s.logger.Info("User updated successfully", "user_id", id, "email", req.Email)

	return &models.UserResponse{
		ID:        updatedUser.ID,
		Email:     updatedUser.Email,
		Name:      updatedUser.Name,
		CreatedAt: updatedUser.CreatedAt,
		UpdatedAt: updatedUser.UpdatedAt,
	}, nil
}

func (s *UserService) DeleteUser(id int) error {
	// Check if user exists
	_, err := s.userRepo.FindByID(id)
	if err != nil {
		s.logger.Error("User not found", "error", err, "user_id", id)
		return errors.New("user not found")
	}

	err = s.userRepo.Delete(id)
	if err != nil {
		s.logger.Error("Failed to delete user", "error", err, "user_id", id)
		return err
	}

	s.logger.Info("User deleted successfully", "user_id", id)
	return nil
}
