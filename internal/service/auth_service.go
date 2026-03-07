package service

import (
	"context"
	"time"

	"github.com/bagasss3/Shortify/internal/config"
	customErr "github.com/bagasss3/Shortify/internal/error"
	"github.com/bagasss3/Shortify/internal/token"
	"github.com/bagasss3/Shortify/pkg/model"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	userRepo   model.UserRepository
	tokenMaker token.Maker
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo model.UserRepository, tokenMaker token.Maker) model.AuthMethodService {
	return &authService{
		userRepo:   userRepo,
		tokenMaker: tokenMaker,
	}
}

// Register creates a new user
func (s *authService) Register(ctx context.Context, req *model.RegisterUserReq) (*model.User, error) {
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if existingUser != nil {
		return nil, customErr.New(customErr.ErrDuplicate, "user with this email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	user := &model.User{
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	user, err = s.userRepo.Store(user)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	return user, nil
}

// Login authenticates a user and returns access and refresh tokens
func (s *authService) Login(ctx context.Context, req *model.LoginReq) (*model.LoginResponse, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if user == nil {
		return nil, customErr.New(customErr.ErrUnauthorized, "invalid email or password")
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, customErr.New(customErr.ErrUnauthorized, "invalid email or password")
	}

	// Create access token
	accessTokenDuration := config.AccessTokenDuration()
	accessToken, accessPayload, err := s.tokenMaker.CreateToken(user.ID, accessTokenDuration)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	// Create refresh token
	refreshTokenDuration := config.RefreshTokenDuration()
	refreshToken, refreshPayload, err := s.tokenMaker.CreateToken(user.ID, refreshTokenDuration)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	// Remove password from response
	user.Password = ""

	return &model.LoginResponse{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessPayload.ExpiredAt.Format(time.RFC3339),
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshPayload.ExpiredAt.Format(time.RFC3339),
		User:                  *user,
	}, nil
}

// RefreshToken creates new access and refresh tokens using a valid refresh token
func (s *authService) RefreshToken(ctx context.Context, req *model.RefreshTokenReq) (*model.LoginResponse, error) {
	// Verify the refresh token
	payload, err := s.tokenMaker.VerifyToken(req.RefreshToken)
	if err != nil {
		return nil, customErr.New(customErr.ErrUnauthorized, err.Error())
	}

	// Get user from payload
	user, err := s.userRepo.FindByID(payload.UserID)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if user == nil {
		return nil, customErr.New(customErr.ErrUnauthorized, "user not found")
	}

	// Create new access token
	accessTokenDuration := config.AccessTokenDuration()
	accessToken, accessPayload, err := s.tokenMaker.CreateToken(user.ID, accessTokenDuration)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	// Create new refresh token
	refreshTokenDuration := config.RefreshTokenDuration()
	refreshToken, refreshPayload, err := s.tokenMaker.CreateToken(user.ID, refreshTokenDuration)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	// Remove password from response
	user.Password = ""

	return &model.LoginResponse{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessPayload.ExpiredAt.Format(time.RFC3339),
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshPayload.ExpiredAt.Format(time.RFC3339),
		User:                  *user,
	}, nil
}
