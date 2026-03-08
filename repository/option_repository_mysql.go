package repository

import (
	"context"
	"errors"

	"github.com/KOMKZ/go-yogan-domain-option/model"
	"github.com/KOMKZ/go-yogan-framework/database"
	"gorm.io/gorm"
)

type OptionMySQLRepository struct {
	base *database.BaseRepository[model.Option]
	db   *gorm.DB
}

func NewOptionMySQLRepository(db *gorm.DB) *OptionMySQLRepository {
	return &OptionMySQLRepository{
		base: database.NewBaseRepository[model.Option](db),
		db:   db,
	}
}

func (r *OptionMySQLRepository) FindAll(ctx context.Context) ([]model.Option, error) {
	var opts []model.Option
	err := r.db.WithContext(ctx).Order("group_type ASC, `key` ASC").Find(&opts).Error
	return opts, err
}

func (r *OptionMySQLRepository) FindByID(ctx context.Context, id uint) (*model.Option, error) {
	result, err := r.base.FindByID(ctx, id)
	if errors.Is(err, database.ErrRecordNotFound) {
		return nil, nil
	}
	return result, err
}

func (r *OptionMySQLRepository) FindByKey(ctx context.Context, key string) (*model.Option, error) {
	var opt model.Option
	err := r.db.WithContext(ctx).Where("`key` = ?", key).First(&opt).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &opt, nil
}

func (r *OptionMySQLRepository) FindByGroupType(ctx context.Context, groupType string) ([]model.Option, error) {
	var opts []model.Option
	err := r.db.WithContext(ctx).Where("group_type = ?", groupType).Order("`key` ASC").Find(&opts).Error
	return opts, err
}

func (r *OptionMySQLRepository) ExistsByKey(ctx context.Context, key string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Option{}).Where("`key` = ?", key).Count(&count).Error
	return count > 0, err
}

func (r *OptionMySQLRepository) Create(ctx context.Context, option *model.Option) error {
	return r.base.Create(ctx, option)
}

func (r *OptionMySQLRepository) Update(ctx context.Context, option *model.Option) error {
	return r.base.Update(ctx, option)
}

func (r *OptionMySQLRepository) DeleteByID(ctx context.Context, id uint) error {
	return r.base.Delete(ctx, id)
}

func (r *OptionMySQLRepository) DeleteByKey(ctx context.Context, key string) error {
	return r.db.WithContext(ctx).Where("`key` = ?", key).Delete(&model.Option{}).Error
}
