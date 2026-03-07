package model

import (
	"context"

	"gorm.io/gorm"
)

type (
	GenericMethodRepository[T any] interface {
		Count(ctx context.Context, selectJoin *GormSelectJoin, conditions []*GormWhere) (int64, error)
		Store(ctx context.Context, req *T) (*T, error)
		StoreWithTx(ctx context.Context, tx *gorm.DB, req *T) (*T, error)
		StoreBatch(ctx context.Context, reqs []*T) ([]*T, error)
		StoreBatchWithTx(ctx context.Context, tx *gorm.DB, reqs []*T) ([]*T, error)
		Update(ctx context.Context, req *T, id int) (*T, int, error)
		UpdateMap(ctx context.Context, updates map[string]interface{}, id int) (*T, int, error)
		UpdateWithTx(ctx context.Context, tx *gorm.DB, req *T, id int) (*T, int, error)
		UpdateMapWithTx(ctx context.Context, tx *gorm.DB, updates map[string]interface{}, id int) (*T, int, error)
		FindBy(ctx context.Context, selectJoin *GormSelectJoin, conditions []*GormWhere) (*T, error)
		FindAllBy(ctx context.Context, pagination Pagination, selectJoin *GormSelectJoin, conditions []*GormWhere) ([]*T, error)
		Delete(ctx context.Context, id int) (int, error)
		DeleteWithTx(ctx context.Context, tx *gorm.DB, id int) (int, error)
		DeleteBy(ctx context.Context, conditions []*GormWhere) (int, error)
		DeleteByWithTx(ctx context.Context, tx *gorm.DB, conditions []*GormWhere) (int, error)

		// redis implementation
		PluckAllBy(ctx context.Context, pagination Pagination, conditions []*GormWhere) ([]int64, error)
		FindAllByIDs(ctx context.Context, ids []int64) ([]*T, error)
		FindByID(ctx context.Context, id int) (*T, error)
	}
)
