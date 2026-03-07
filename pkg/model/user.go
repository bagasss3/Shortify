package model

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type (
	UserRepository interface {
		FindByID(id string) (*User, error)
		FindByEmail(email string) (*User, error)
		Store(user *User) (*User, error)
		FindAll(ctx context.Context, pagination Pagination) ([]*User, error)
		Count(ctx context.Context) (int64, error)
		Delete(ctx context.Context, id string) error
		Update(ctx context.Context, user *User) (*User, error)
	}

	UserMethodService interface {
		FindAll(ctx context.Context, pagination Pagination) ([]*User, int64, error)
		FindByID(ctx context.Context, id string) (*User, error)
		Create(ctx context.Context, req *RegisterUserReq) (*User, error)
		Update(ctx context.Context, id string, req *UpdateUserReq) (*User, error)
		Delete(ctx context.Context, id string) error
	}

	UpdateUserReq struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"omitempty,min=6"`
	}
)

type User struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid"`
	Email     string    `json:"email" gorm:"type:text;not null;unique"`
	Password  string    `json:"password" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
}

// BeforeCreate hook to generate UUID before inserting
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}
