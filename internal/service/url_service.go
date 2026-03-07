package service

import (
	"context"

	customErr "github.com/bagasss3/Shortify/internal/error"
	"github.com/bagasss3/Shortify/pkg/model"
	"github.com/google/uuid"
)

type urlService struct {
	urlRepo model.UrlRepository
}

// NewUrlService creates a new URL service
func NewUrlService(urlRepo model.UrlRepository) model.UrlMethodService {
	return &urlService{
		urlRepo: urlRepo,
	}
}

// FindAll returns all URLs with pagination
func (s *urlService) FindAll(ctx context.Context, pagination model.Pagination) ([]*model.Url, int64, error) {
	urls, err := s.urlRepo.FindAll(ctx, pagination)
	if err != nil {
		return nil, 0, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	total, err := s.urlRepo.Count(ctx)
	if err != nil {
		return nil, 0, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	return urls, total, nil
}

// FindByID finds a URL by ID
func (s *urlService) FindByID(ctx context.Context, id string) (*model.Url, error) {
	url, err := s.urlRepo.FindByID(ctx, id)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if url == nil {
		return nil, customErr.New(customErr.ErrRecordNotFound, "URL not found")
	}
	return url, nil
}

// Create creates a new URL
func (s *urlService) Create(ctx context.Context, req *model.CreateUrl, userID string) (*model.Url, error) {
	// Check if shortener URL already exists
	existing, err := s.urlRepo.FindByShortenerUrl(ctx, req.ShortenerUrl)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if existing != nil {
		return nil, customErr.New(customErr.ErrDuplicate, "shortener URL already exists")
	}

	url := &model.Url{
		ID:           uuid.New().String(),
		OriginalUrl:  req.OriginalUrl,
		ShortenerUrl: req.ShortenerUrl,
		CreatedBy:    userID,
		UpdatedBy:    userID,
	}

	url, err = s.urlRepo.Store(ctx, url)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	return url, nil
}

// Update updates a URL
func (s *urlService) Update(ctx context.Context, id string, req *model.UpdateUrlReq, userID string) (*model.Url, error) {
	// Find existing URL
	url, err := s.urlRepo.FindByID(ctx, id)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if url == nil {
		return nil, customErr.New(customErr.ErrRecordNotFound, "URL not found")
	}

	// Check if new shortener URL is already taken by another URL
	if req.ShortenerUrl != url.ShortenerUrl {
		existing, err := s.urlRepo.FindByShortenerUrl(ctx, req.ShortenerUrl)
		if err != nil {
			return nil, customErr.New(customErr.ErrInternalServer, err.Error())
		}
		if existing != nil && existing.ID != id {
			return nil, customErr.New(customErr.ErrDuplicate, "shortener URL already exists")
		}
	}

	url.OriginalUrl = req.OriginalUrl
	url.ShortenerUrl = req.ShortenerUrl
	url.UpdatedBy = userID

	url, err = s.urlRepo.Update(ctx, id, url)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}

	return url, nil
}

// Delete deletes a URL
func (s *urlService) Delete(ctx context.Context, id string) error {
	// Check if URL exists
	url, err := s.urlRepo.FindByID(ctx, id)
	if err != nil {
		return customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if url == nil {
		return customErr.New(customErr.ErrRecordNotFound, "URL not found")
	}

	err = s.urlRepo.Delete(ctx, id)
	if err != nil {
		return customErr.New(customErr.ErrInternalServer, err.Error())
	}

	return nil
}

// Redirect finds a URL by shortener URL for redirection (public access)
func (s *urlService) Redirect(ctx context.Context, shortenerUrl string) (*model.Url, error) {
	url, err := s.urlRepo.FindByShortenerUrl(ctx, shortenerUrl)
	if err != nil {
		return nil, customErr.New(customErr.ErrInternalServer, err.Error())
	}
	if url == nil {
		return nil, customErr.New(customErr.ErrRecordNotFound, "URL not found")
	}
	return url, nil
}
