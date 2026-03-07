package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/bagasss3/Shortify/internal/config"
	"github.com/bagasss3/Shortify/pkg/model"
	"github.com/bagasss3/go-utils"
	"github.com/redis/go-redis/v9"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type (
	genericRepository[T any] struct {
		db        *gorm.DB
		redis     *redis.Client
		tableName string
	}
)

func ModuleGenericRepository[T any](db *gorm.DB, redis *redis.Client, tableName string) model.GenericMethodRepository[T] {
	return &genericRepository[T]{db: db, redis: redis, tableName: tableName}
}

func (r *genericRepository[T]) Count(ctx context.Context, selectJoin *model.GormSelectJoin, conditions []*model.GormWhere) (int64, error) {
	var total int64
	query := r.db.WithContext(ctx).Table(r.tableName)
	for _, condition := range conditions {
		query = query.Where(condition.Where, condition.Value...)
	}

	if selectJoin != nil {
		query = query.Select(selectJoin.Select).Joins(selectJoin.Join)
	} else {
		query = query.Select("*")
	}

	err := query.Count(&total).Error
	return total, err
}

func (r *genericRepository[T]) Store(ctx context.Context, req *T) (*T, error) {
	err := r.db.WithContext(ctx).Table(r.tableName).Create(req).Error
	return req, err
}

func (r *genericRepository[T]) StoreWithTx(ctx context.Context, tx *gorm.DB, req *T) (*T, error) {
	err := tx.WithContext(ctx).Table(r.tableName).Create(req).Error
	return req, err
}

func (r *genericRepository[T]) StoreBatch(ctx context.Context, reqs []*T) ([]*T, error) {
	err := r.db.WithContext(ctx).Table(r.tableName).Create(&reqs).Error
	return reqs, err
}

func (r *genericRepository[T]) StoreBatchWithTx(ctx context.Context, tx *gorm.DB, reqs []*T) ([]*T, error) {
	err := tx.WithContext(ctx).Table(r.tableName).Create(&reqs).Error
	return reqs, err
}

func (r *genericRepository[T]) Update(ctx context.Context, req *T, id int) (*T, int, error) {
	query := r.db.WithContext(ctx).Table(r.tableName).Model(new(T)).Where("id = ?", id).Updates(req)
	if query.Error != nil {
		return nil, 0, query.Error
	}

	if !config.DisableCaching() {
		cacheKey := fmt.Sprintf("%s:%d", r.tableName, id)
		err := r.redis.Del(ctx, cacheKey).Err()
		if err != nil {
			log.Error(err)
		}
	}

	return req, int(query.RowsAffected), query.Error
}

func (r *genericRepository[T]) UpdateMap(ctx context.Context, updates map[string]interface{}, id int) (*T, int, error) {
	query := r.db.WithContext(ctx).Table(r.tableName).Model(new(T)).Where("id = ?", id).Updates(updates)
	if query.Error != nil {
		return nil, 0, query.Error
	}

	var result T
	err := r.db.WithContext(ctx).Table(r.tableName).Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, int(query.RowsAffected), err
	}

	if !config.DisableCaching() {
		cacheKey := fmt.Sprintf("%s:%d", r.tableName, id)
		err := r.redis.Del(ctx, cacheKey).Err()
		if err != nil {
			log.Error(err)
		}
	}

	return &result, int(query.RowsAffected), nil
}

func (r *genericRepository[T]) UpdateWithTx(ctx context.Context, tx *gorm.DB, req *T, id int) (*T, int, error) {
	query := tx.WithContext(ctx).Table(r.tableName).Model(new(T)).Where("id = ?", id).Updates(req)
	if query.Error != nil {
		return nil, 0, query.Error
	}

	if !config.DisableCaching() {
		cacheKey := fmt.Sprintf("%s:%d", r.tableName, id)
		err := r.redis.Del(ctx, cacheKey).Err()
		if err != nil {
			log.Error(err)
		}
	}

	return req, int(query.RowsAffected), query.Error
}

func (r *genericRepository[T]) UpdateMapWithTx(ctx context.Context, tx *gorm.DB, updates map[string]interface{}, id int) (*T, int, error) {
	query := tx.WithContext(ctx).Table(r.tableName).Model(new(T)).Where("id = ?", id).Updates(updates)
	if query.Error != nil {
		return nil, 0, query.Error
	}

	var result T
	err := tx.WithContext(ctx).Table(r.tableName).Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, int(query.RowsAffected), err
	}

	if !config.DisableCaching() {
		cacheKey := fmt.Sprintf("%s:%d", r.tableName, id)
		err := r.redis.Del(ctx, cacheKey).Err()
		if err != nil {
			log.Error(err)
		}
	}

	return &result, int(query.RowsAffected), nil
}

func (r *genericRepository[T]) FindBy(ctx context.Context, selectJoin *model.GormSelectJoin, conditions []*model.GormWhere) (*T, error) {
	var result T
	query := r.db.WithContext(ctx).Table(r.tableName)
	for _, condition := range conditions {
		query = query.Where(condition.Where, condition.Value...)
	}
	if selectJoin != nil {
		query = query.Select(selectJoin.Select).Joins(selectJoin.Join)
	} else {
		query = query.Select("*")
	}
	err := query.First(&result).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &result, err
}

func (r *genericRepository[T]) FindAllBy(ctx context.Context, pagination model.Pagination, selectJoin *model.GormSelectJoin, conditions []*model.GormWhere) ([]*T, error) {
	var result []*T
	query := r.db.WithContext(ctx).Table(r.tableName)
	if pagination.Page != 0 && pagination.Limit != 0 {
		query = query.Offset((pagination.Page - 1) * pagination.Limit).Limit(pagination.Limit)
	}
	for _, condition := range conditions {
		query = query.Where(condition.Where, condition.Value...)
	}
	if len(pagination.OrderFields) > 0 {
		for _, field := range pagination.OrderFields {
			query = query.Order(fmt.Sprintf("%s %s", field, pagination.GetOrder()))
		}
	} else {
		orderField := "created_at"
		if selectJoin != nil && selectJoin.Join != "" {
			orderField = fmt.Sprintf("%s.created_at", r.tableName)
		}
		query = query.Order(fmt.Sprintf("%s %s", orderField, pagination.GetOrder()))
	}
	if selectJoin != nil {
		query = query.Select(selectJoin.Select).Joins(selectJoin.Join)
	} else {
		query = query.Select("*")
	}
	err := query.Find(&result).Error
	return result, err
}

func (r *genericRepository[T]) PluckAllBy(ctx context.Context, pagination model.Pagination, conditions []*model.GormWhere) ([]int64, error) {
	var result []int64
	query := r.db.WithContext(ctx).Table(r.tableName)
	if pagination.Page != 0 && pagination.Limit != 0 {
		query = query.Offset((pagination.Page - 1) * pagination.Limit).Limit(pagination.Limit)
	}
	for _, condition := range conditions {
		query = query.Where(condition.Where, condition.Value...)
	}
	if len(pagination.OrderFields) > 0 {
		for _, field := range pagination.OrderFields {
			query = query.Order(fmt.Sprintf("%s %s", field, pagination.GetOrder()))
		}
	} else {
		query = query.Order(fmt.Sprintf("created_at %s", pagination.GetOrder()))
	}

	err := query.Pluck("id", &result).Error
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *genericRepository[T]) FindAllByIDs(ctx context.Context, ids []int64) (results []*T, err error) {
	var wg sync.WaitGroup
	resChan := make(chan struct {
		id  int64
		obj *T
	}, len(ids))
	errChan := make(chan error, len(ids))

	for _, id := range ids {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()

			data, err := r.FindByID(ctx, int(id))
			if err != nil {
				errChan <- err
				return
			}
			if data != nil {
				resChan <- struct {
					id  int64
					obj *T
				}{id: id, obj: data}
			}
		}(id)
	}

	wg.Wait()
	close(resChan)
	close(errChan)

	var errors []error
	for e := range errChan {
		errors = append(errors, e)
	}
	if len(errors) > 0 {
		err = fmt.Errorf("errors occurred: %v", errors)
	}

	dataMap := make(map[int64]*T)
	for item := range resChan {
		dataMap[item.id] = item.obj
	}

	for _, id := range ids {
		if item, ok := dataMap[id]; ok {
			results = append(results, item)
		}
	}

	return results, err
}

func (r *genericRepository[T]) FindByID(ctx context.Context, id int) (*T, error) {
	cacheKey := fmt.Sprintf("%s:%d", r.tableName, id)

	if !config.DisableCaching() {
		cache, err := r.redis.Get(ctx, cacheKey).Result()
		if err == nil {
			var data *T
			if err := json.Unmarshal([]byte(cache), &data); err != nil {
				log.Error(err)
				return nil, err
			}

			return data, nil
		}
	}

	var data *T
	res := r.db.WithContext(ctx).Where("id = ?", id).Take(&data).Error
	switch res {
	case nil:
		err := r.redis.Set(ctx, cacheKey, utils.Dump(data), config.RedisExpired()).Err()
		if err != nil {
			log.Error(err)
		}
	case gorm.ErrRecordNotFound:
		return nil, nil
	default:
		log.Error(res)
		return nil, res
	}

	return data, nil
}

func (r *genericRepository[T]) Delete(ctx context.Context, id int) (int, error) {
	query := r.db.WithContext(ctx).Table(r.tableName).Where("id = ?", id).Delete(new(T))
	if query.Error != nil {
		return 0, query.Error
	}

	if !config.DisableCaching() {
		cacheKey := fmt.Sprintf("%s:%d", r.tableName, id)
		err := r.redis.Del(ctx, cacheKey).Err()
		if err != nil {
			log.Error(err)
		}
	}

	return int(query.RowsAffected), query.Error
}

func (r *genericRepository[T]) DeleteWithTx(ctx context.Context, tx *gorm.DB, id int) (int, error) {
	query := tx.WithContext(ctx).Table(r.tableName).Where("id = ?", id).Delete(new(T))
	if query.Error != nil {
		return 0, query.Error
	}

	if !config.DisableCaching() {
		cacheKey := fmt.Sprintf("%s:%d", r.tableName, id)
		err := r.redis.Del(ctx, cacheKey).Err()
		if err != nil {
			log.Error(err)
		}
	}

	return int(query.RowsAffected), query.Error
}

func (r *genericRepository[T]) DeleteBy(ctx context.Context, conditions []*model.GormWhere) (int, error) {
	query := r.db.WithContext(ctx).Table(r.tableName)
	for _, condition := range conditions {
		query = query.Where(condition.Where, condition.Value...)
	}
	query = query.Delete(new(T))
	return int(query.RowsAffected), query.Error
}

func (r *genericRepository[T]) DeleteByWithTx(ctx context.Context, tx *gorm.DB, conditions []*model.GormWhere) (int, error) {
	var ids []int
	fetchQuery := r.db.WithContext(ctx).Table(r.tableName).Select("id")
	for _, condition := range conditions {
		fetchQuery = fetchQuery.Where(condition.Where, condition.Value...)
	}
	if err := fetchQuery.Scan(&ids).Error; err != nil {
		return 0, err
	}

	if len(ids) == 0 {
		return 0, nil
	}

	deleteQuery := tx.WithContext(ctx).Table(r.tableName).Where("id IN ?", ids).Delete(new(T))
	if deleteQuery.Error != nil {
		return 0, deleteQuery.Error
	}

	if !config.DisableCaching() {
		cacheKeys := make([]string, len(ids))
		for i, id := range ids {
			cacheKeys[i] = fmt.Sprintf("%s:%d", r.tableName, id)
		}

		if err := r.redis.Del(ctx, cacheKeys...).Err(); err != nil {
			log.Error(err)
		}
	}

	return int(deleteQuery.RowsAffected), nil
}
