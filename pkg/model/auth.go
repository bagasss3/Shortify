package model

import "context"

type (
	AuthMethodService interface {
		Register(ctx context.Context, req *RegisterUserReq) (*User, error)
		Login(ctx context.Context, req *LoginReq) (*LoginResponse, error)
		RefreshToken(ctx context.Context, req *RefreshTokenReq) (*LoginResponse, error)
	}
)

type LoginReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RegisterUserReq struct {
	Email      string `json:"email" validate:"required,email"`
	Password   string `json:"password" validate:"required"`
	RePassword string `json:"re_password" validate:"required,eqfield=Password"`
}

// LoginResponse contains the access and refresh tokens
type LoginResponse struct {
	AccessToken          string `json:"access_token"`
	AccessTokenExpiresAt string `json:"access_token_expires_at"`
	RefreshToken         string `json:"refresh_token"`
	RefreshTokenExpiresAt string `json:"refresh_token_expires_at"`
	User                 User   `json:"user"`
}

// RefreshTokenReq contains the refresh token
type RefreshTokenReq struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}
