package service

import (
	"context"

	customErr "github.com/bagasss3/Shortify/internal/error"
	"github.com/bagasss3/Shortify/pkg/model"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserMethodService defines the user service interface
type UserMethodService interface {
	FindAll(ctx context.Context, pagination model.Pagination) ([]*model.User, int64, error)
	FindByID(ctx context.Context, id string) (*model.User, error)
	Create(ctx context.Context, req *model.RegisterUserReq) (*model.User, error)
	Update(ctx context.Context, id string, req *model.UpdateUserReq) (*model.User, error)
	Delete(ctx context.Context, id string) error
}

type userService struct {
	userRepo model.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo model.UserRepository) UserMethodService {
	return &userService{
		userRepo: userRepo,
	}
}

// FindAll returns all users with pagination
func (s *userService) FindAll(ctx context.Context, pagination model.Pagination) ([]*model.User, int64, error) {
	users, err := s.userRepo.FindAll(ctx, pagination)
	if err != nil {
		return nil, 0, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	total, err := s.userRepo.Count(ctx)
	if err != nil {
		return nil, 0, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	// Remove passwords from response
	for _, user := range users {
		user.Password = ""
	}

	return users, total, nil
}

// FindByID finds a user by ID
func (s *userService) FindByID(ctx context.Context, id string) (*model.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if user == nil {
		return nil, customErr.New(customErr.ErrRecordNotFound, "user not found")
	}

	user.Password = ""
	return user, nil
}

// Create creates a new user
func (s *userService) Create(ctx context.Context, req *model.RegisterUserReq) (*model.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if existingUser != nil {
		return nil, customErr.New(customErr.ErrDuplicate, "user with this email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	// Create user with generated UUID
	user := &model.User{
		ID:       uuid.New().String(),
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	user, err = s.userRepo.Store(user)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	user.Password = ""
	return user, nil
}

// Update updates a user
func (s *userService) Update(ctx context.Context, id string, req *model.UpdateUserReq) (*model.User, error) {
	// Find existing user
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if user == nil {
		return nil, customErr.New(customErr.ErrRecordNotFound, "user not found")
	}

	// Check if email is being changed and if it's already taken
	if req.Email != user.Email {
		existingUser, err := s.userRepo.FindByEmail(req.Email)
		if err != nil {
			return nil, customErr.New(customErr.ErrInternalServer, err.Error())
		}
		if existingUser != nil {
			return nil, customErr.New(customErr.ErrDuplicate, "email already in use")
		}
		user.Email = req.Email
	}

	// Update password if provided
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, customErr.New(customErr.ErrInternalServer, err.Error())
		}
		user.Password = string(hashedPassword)
	}

	// Use repository Update method
	user, err = s.userRepo.Update(ctx, user)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	user.Password = ""
	return user, nil
}

// Delete deletes a user
func (s *userService) Delete(ctx context.Context, id string) error {
	// Check if user exists
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if user == nil {
		return customErr.New(customErr.ErrRecordNotFound, "user not found")
	}

	// Use repository Delete method
	err = s.userRepo.Delete(ctx, id)
	if err != nil {
		return customErr.New(customErr.ErrInternalServer, err.Error())
	}

	return nil
}
