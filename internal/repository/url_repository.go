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

type urlRepository struct {
	db    *gorm.DB
	redis *redis.Client
}

const (
	urlBucketKeyFormat       = "url:bucket:%s"
	urlHashFieldData         = "data"
	urlHashFieldVisits       = "visits"
	urlHashFieldStats        = "stats"
	urlShortCodeLookupFormat = "url:lookup:short:%s"
	urlCacheExpiration       = 24 * time.Hour
)

func NewUrlRepository(db *gorm.DB, redis *redis.Client) model.UrlRepository {
	return &urlRepository{db: db, redis: redis}
}

func (r *urlRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Url{}).Count(&count).Error
	return count, err
}

func (r *urlRepository) Store(ctx context.Context, url *model.Url) (*model.Url, error) {
	err := r.db.WithContext(ctx).Create(url).Error
	if err != nil {
		return nil, err
	}

	if !config.DisableCaching() {
		r.cacheUrlInHash(ctx, url)
	}

	return url, nil
}

func (r *urlRepository) FindByID(ctx context.Context, id string) (*model.Url, error) {
	if !config.DisableCaching() {
		cached := r.getFromHash(ctx, id)
		if cached != nil {
			return cached, nil
		}
	}

	var url model.Url
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&url).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if !config.DisableCaching() {
		r.cacheUrlInHash(ctx, &url)
	}

	return &url, nil
}

func (r *urlRepository) Update(ctx context.Context, id string, url *model.Url) (*model.Url, error) {
	if !config.DisableCaching() {
		oldUrl, _ := r.FindByID(ctx, id)
		if oldUrl != nil && oldUrl.ShortenerUrl != url.ShortenerUrl {
			r.deleteShortCodeLookup(ctx, oldUrl.ShortenerUrl)
		}
	}

	err := r.db.WithContext(ctx).Model(&model.Url{}).Where("id = ?", id).Updates(url).Error
	if err != nil {
		return nil, err
	}

	if !config.DisableCaching() {
		r.deleteHashBucket(ctx, id)
	}

	return r.FindByID(ctx, id)
}

func (r *urlRepository) Delete(ctx context.Context, id string) error {
	if !config.DisableCaching() {
		url, _ := r.FindByID(ctx, id)
		if url != nil {
			r.deleteShortCodeLookup(ctx, url.ShortenerUrl)
		}
	}

	if !config.DisableCaching() {
		r.deleteHashBucket(ctx, id)
	}

	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Url{}).Error
}

func (r *urlRepository) FindAll(ctx context.Context, pagination model.Pagination) ([]*model.Url, error) {
	var urls []*model.Url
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

	err := query.Find(&urls).Error
	return urls, err
}

func (r *urlRepository) FindByShortenerUrl(ctx context.Context, shortenerUrl string) (*model.Url, error) {
	if !config.DisableCaching() {
		urlID := r.getUrlIDByShortCode(ctx, shortenerUrl)
		if urlID != "" {
			url := r.getFromHash(ctx, urlID)
			if url != nil {
				return url, nil
			}
		}
	}

	var url model.Url
	err := r.db.WithContext(ctx).Where("shortener_url = ?", shortenerUrl).First(&url).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if !config.DisableCaching() {
		r.cacheUrlInHash(ctx, &url)
	}

	return &url, nil
}

func (r *urlRepository) cacheUrlInHash(ctx context.Context, url *model.Url) {
	bucketKey := fmt.Sprintf(urlBucketKeyFormat, url.ID)

	data, err := json.Marshal(url)
	if err != nil {
		log.WithError(err).Error("Failed to marshal URL for caching")
		return
	}

	pipe := r.redis.Pipeline()
	pipe.HSet(ctx, bucketKey, urlHashFieldData, data)
	pipe.HSetNX(ctx, bucketKey, urlHashFieldVisits, 0)
	pipe.HSetNX(ctx, bucketKey, urlHashFieldStats, "{}")
	pipe.Expire(ctx, bucketKey, urlCacheExpiration)

	lookupKey := fmt.Sprintf(urlShortCodeLookupFormat, url.ShortenerUrl)
	pipe.Set(ctx, lookupKey, url.ID, urlCacheExpiration)

	if _, err := pipe.Exec(ctx); err != nil {
		log.WithError(err).Error("Failed to cache URL in hash")
	}
}

func (r *urlRepository) getFromHash(ctx context.Context, urlID string) *model.Url {
	bucketKey := fmt.Sprintf(urlBucketKeyFormat, urlID)

	data, err := r.redis.HGet(ctx, bucketKey, urlHashFieldData).Result()
	if err != nil {
		return nil
	}

	var url model.Url
	if err := json.Unmarshal([]byte(data), &url); err != nil {
		return nil
	}

	return &url
}

func (r *urlRepository) getUrlIDByShortCode(ctx context.Context, shortCode string) string {
	lookupKey := fmt.Sprintf(urlShortCodeLookupFormat, shortCode)
	urlID, err := r.redis.Get(ctx, lookupKey).Result()
	if err != nil {
		return ""
	}
	return urlID
}

func (r *urlRepository) deleteHashBucket(ctx context.Context, urlID string) {
	bucketKey := fmt.Sprintf(urlBucketKeyFormat, urlID)

	if err := r.redis.Del(ctx, bucketKey).Err(); err != nil {
		log.WithError(err).Error("Failed to delete hash bucket")
	}
}

func (r *urlRepository) deleteShortCodeLookup(ctx context.Context, shortCode string) {
	lookupKey := fmt.Sprintf(urlShortCodeLookupFormat, shortCode)
	if err := r.redis.Del(ctx, lookupKey).Err(); err != nil {
		log.WithError(err).Error("Failed to delete short_code lookup")
	}
}

func (r *urlRepository) IncrementVisits(ctx context.Context, urlID string) error {
	if config.DisableCaching() {
		return nil
	}

	bucketKey := fmt.Sprintf(urlBucketKeyFormat, urlID)
	return r.redis.HIncrBy(ctx, bucketKey, urlHashFieldVisits, 1).Err()
}

func (r *urlRepository) GetVisits(ctx context.Context, urlID string) (int64, error) {
	if config.DisableCaching() {
		return 0, nil
	}

	bucketKey := fmt.Sprintf(urlBucketKeyFormat, urlID)
	count, err := r.redis.HGet(ctx, bucketKey, urlHashFieldVisits).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return count, err
}

func (r *urlRepository) UpdateStats(ctx context.Context, urlID string, stats map[string]interface{}) error {
	if config.DisableCaching() {
		return nil
	}

	bucketKey := fmt.Sprintf(urlBucketKeyFormat, urlID)

	data, err := json.Marshal(stats)
	if err != nil {
		return err
	}

	return r.redis.HSet(ctx, bucketKey, urlHashFieldStats, data).Err()
}

func (r *urlRepository) GetStats(ctx context.Context, urlID string) (map[string]interface{}, error) {
	bucketKey := fmt.Sprintf(urlBucketKeyFormat, urlID)

	data, err := r.redis.HGet(ctx, bucketKey, urlHashFieldStats).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var stats map[string]interface{}
	if err := json.Unmarshal([]byte(data), &stats); err != nil {
		return nil, err
	}

	return stats, nil
}
