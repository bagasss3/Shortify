package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bagasss3/Shortify/internal/config"
	"github.com/bagasss3/Shortify/pkg/model"
	"github.com/redis/go-redis/v9"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type userRepository struct {
	db    *gorm.DB
	redis *redis.Client
}

// Hash-based cache structure
const (
	userBucketKeyFormat   = "user:bucket:%s"
	userHashFieldData     = "data"
	userEmailLookupFormat = "user:lookup:email:%s"
	userCacheExpiration   = 10 * time.Minute
)

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB, redis *redis.Client) model.UserRepository {
	return &userRepository{db: db, redis: redis}
}

// FindAll returns all users with pagination
func (r *userRepository) FindAll(ctx context.Context, pagination model.Pagination) ([]*model.User, error) {
	var users []*model.User
	query := r.db.WithContext(ctx)

	if pagination.Page > 0 && pagination.Limit > 0 {
		offset := (pagination.Page - 1) * pagination.Limit
		query = query.Offset(offset).Limit(pagination.Limit)
	}

	if pagination.Order == "DESC" {
		query = query.Order("created_at DESC")
	} else {
		query = query.Order("created_at ASC")
	}

	err := query.Find(&users).Error
	return users, err
}

// Count returns total number of users
func (r *userRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.User{}).Count(&count).Error
	return count, err
}

// FindByID finds a user by ID with hash-based caching
func (r *userRepository) FindByID(id string) (*model.User, error) {
	ctx := context.Background()

	if !config.DisableCaching() {
		cached := r.getFromHash(ctx, id)
		if cached != nil {
			return cached, nil
		}
	}

	var user model.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if !config.DisableCaching() {
		r.cacheUserInHash(ctx, &user)
	}

	return &user, nil
}

// FindByEmail finds a user by email with hash-based caching
func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	ctx := context.Background()

	if !config.DisableCaching() {
		userID := r.getUserIDByEmail(ctx, email)
		if userID != "" {
			user := r.getFromHash(ctx, userID)
			if user != nil {
				return user, nil
			}
		}
	}

	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if !config.DisableCaching() {
		r.cacheUserInHash(ctx, &user)
	}

	return &user, nil
}

// Store creates a new user and caches it
func (r *userRepository) Store(user *model.User) (*model.User, error) {
	err := r.db.Create(user).Error
	if err != nil {
		return nil, err
	}

	if !config.DisableCaching() {
		r.cacheUserInHash(context.Background(), user)
	}

	return user, nil
}

// Update updates a user
func (r *userRepository) Update(ctx context.Context, user *model.User) (*model.User, error) {
	err := r.db.WithContext(ctx).Save(user).Error
	if err != nil {
		return nil, err
	}

	if !config.DisableCaching() {
		r.deleteHashBucket(ctx, user.ID)
		r.cacheUserInHash(ctx, user)
	}

	return user, nil
}

// Delete deletes a user by ID
func (r *userRepository) Delete(ctx context.Context, id string) error {
	if !config.DisableCaching() {
		user, _ := r.FindByID(id)
		if user != nil {
			r.deleteHashBucket(ctx, id)
			r.deleteEmailLookup(ctx, user.Email)
		}
	}

	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.User{}).Error
}

// ==================== Cache Helper Methods ====================

func (r *userRepository) cacheUserInHash(ctx context.Context, user *model.User) {
	bucketKey := fmt.Sprintf(userBucketKeyFormat, user.ID)
	data, err := json.Marshal(user)
	if err != nil {
		log.WithError(err).Error("Failed to marshal user for caching")
		return
	}

	pipe := r.redis.Pipeline()
	pipe.HSet(ctx, bucketKey, userHashFieldData, data)
	pipe.Expire(ctx, bucketKey, userCacheExpiration)

	lookupKey := fmt.Sprintf(userEmailLookupFormat, user.Email)
	pipe.Set(ctx, lookupKey, user.ID, userCacheExpiration)

	if _, err := pipe.Exec(ctx); err != nil {
		log.WithError(err).Error("Failed to cache user in hash")
	}
}

func (r *userRepository) getFromHash(ctx context.Context, userID string) *model.User {
	bucketKey := fmt.Sprintf(userBucketKeyFormat, userID)
	data, err := r.redis.HGet(ctx, bucketKey, userHashFieldData).Result()
	if err != nil {
		return nil
	}

	var user model.User
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil
	}
	return &user
}

func (r *userRepository) getUserIDByEmail(ctx context.Context, email string) string {
	lookupKey := fmt.Sprintf(userEmailLookupFormat, email)
	userID, err := r.redis.Get(ctx, lookupKey).Result()
	if err != nil {
		return ""
	}
	return userID
}

func (r *userRepository) deleteHashBucket(ctx context.Context, userID string) {
	bucketKey := fmt.Sprintf(userBucketKeyFormat, userID)
	if err := r.redis.Del(ctx, bucketKey).Err(); err != nil {
		log.WithError(err).Error("Failed to delete user hash bucket")
	}
}

func (r *userRepository) deleteEmailLookup(ctx context.Context, email string) {
	lookupKey := fmt.Sprintf(userEmailLookupFormat, email)
	if err := r.redis.Del(ctx, lookupKey).Err(); err != nil {
		log.WithError(err).Error("Failed to delete user email lookup")
	}
}
