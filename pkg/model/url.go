package model

import (
	"context"
	"time"
)

type (
	UrlRepository interface {
		Count(ctx context.Context) (int64, error)
		Store(ctx context.Context, url *Url) (*Url, error)
		FindByID(ctx context.Context, id string) (*Url, error)
		Update(ctx context.Context, id string, url *Url) (*Url, error)
		Delete(ctx context.Context, id string) error
		FindAll(ctx context.Context, pagination Pagination) ([]*Url, error)
		FindByShortenerUrl(ctx context.Context, shortenerUrl string) (*Url, error)
	}

	UrlMethodService interface {
		FindAll(ctx context.Context, pagination Pagination) ([]*Url, int64, error)
		FindByID(ctx context.Context, id string) (*Url, error)
		Create(ctx context.Context, req *CreateUrl, userID string) (*Url, error)
		Update(ctx context.Context, id string, req *UpdateUrlReq, userID string) (*Url, error)
		Delete(ctx context.Context, id string) error
		Redirect(ctx context.Context, shortenerUrl string) (*Url, error)
	}
)

type Url struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid"`
	OriginalUrl  string    `json:"original_url" gorm:"type:text;not null"`
	ShortenerUrl string    `json:"shortener_url" gorm:"type:text;not null"`
	CreatedBy    string    `json:"created_by" gorm:"type:text;not null"`
	UpdatedBy    string    `json:"updated_by" gorm:"type:text;not null"`
	CreatedAt    time.Time `json:"created_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
}

type CreateUrl struct {
	OriginalUrl  string `json:"original_url" validate:"required,url"`
	ShortenerUrl string `json:"shortener_url" validate:"required"`
}

type UpdateUrlReq struct {
	OriginalUrl  string `json:"original_url" validate:"required,url"`
	ShortenerUrl string `json:"shortener_url" validate:"required"`
}
