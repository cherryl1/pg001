package repository

/*
- Create(ctx, *User) error
- GetByID(ctx, id uint) (*User, error)
- List(ctx, filter, page, size) ([]User, int64,
error)
    同时返回当页数据与总数
- Update(ctx, id uint, fields map[string]any) error
- Delete(ctx, id uint) error（软删除）
- ExistsBy<业务唯一键>(ctx, value) (bool, error)
*/
import (
	"context"
	"fmt"
	"pg001/model"

	"gorm.io/gorm"
)

type assetRepo struct {
	db *gorm.DB
}
type AssetRepo interface {
	Create(ctx context.Context, asset *model.Asset) error
	GetByID(ctx context.Context, id uint) (*model.Asset, error)
}

func NewAssetRepo(db *gorm.DB) AssetRepo {
	return &assetRepo{db: db}
}
func (r *assetRepo) Create(ctx context.Context, ass *model.Asset) error {
	err := gorm.G[model.Asset](r.db).Create(ctx, ass)
	if err != nil {
		return fmt.Errorf("%w创建Asset失败", err)
	}
	return nil
}
func (r *assetRepo) GetByID(ctx context.Context, id uint) (*model.Asset, error) {
	ass, err := gorm.G[model.Asset](r.db).Where("id=?", id).First(ctx)
	if err != nil {
		return nil, fmt.Errorf("%wAssetGetID失败", err)
	}
	return &ass, nil
}
