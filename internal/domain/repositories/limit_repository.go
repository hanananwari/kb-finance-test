package repositories

import (
	"context"
	"errors"
	"kb-finance-test/internal/domain/entities"

	"gorm.io/gorm"
)

// LimitRepository interface
type LimitRepository interface {
	Create(ctx context.Context, limit *entities.CustomerLimit) error
	FindByID(ctx context.Context, id uint) (*entities.CustomerLimit, error)
	FindByCustomerIDAndTenor(ctx context.Context, customerID uint, tenor int) (*entities.CustomerLimit, error)
	FindByCustomerID(ctx context.Context, customerID uint) ([]*entities.CustomerLimit, error)
	Update(ctx context.Context, limit *entities.CustomerLimit) error
	UpdateUsedAmount(ctx context.Context, limitID uint, amount float64) error
	Delete(ctx context.Context, id uint) error
	LockForUpdate(ctx context.Context, customerID uint, tenor int) (*entities.CustomerLimit, error)
}

// GormLimitRepository implementation
type GormLimitRepository struct {
	db *gorm.DB
}

func NewGormLimitRepository(db *gorm.DB) LimitRepository {
	return &GormLimitRepository{db: db}
}

func (r *GormLimitRepository) Create(ctx context.Context, limit *entities.CustomerLimit) error {
	if limit == nil {
		return errors.New("limit cannot be nil")
	}
	return r.db.WithContext(ctx).Create(limit).Error
}

func (r *GormLimitRepository) FindByID(ctx context.Context, id uint) (*entities.CustomerLimit, error) {
	var limit entities.CustomerLimit
	err := r.db.WithContext(ctx).First(&limit, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &limit, nil
}

func (r *GormLimitRepository) FindByCustomerIDAndTenor(ctx context.Context, customerID uint, tenor int) (*entities.CustomerLimit, error) {
	var limit entities.CustomerLimit
	err := r.db.WithContext(ctx).
		Where("customer_id = ? AND tenor = ?", customerID, tenor).
		First(&limit).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &limit, nil
}

func (r *GormLimitRepository) FindByCustomerID(ctx context.Context, customerID uint) ([]*entities.CustomerLimit, error) {
	var limits []*entities.CustomerLimit
	err := r.db.WithContext(ctx).
		Where("customer_id = ?", customerID).
		Order("tenor ASC").
		Find(&limits).Error
	if err != nil {
		return nil, err
	}
	return limits, nil
}

func (r *GormLimitRepository) Update(ctx context.Context, limit *entities.CustomerLimit) error {
	if limit == nil {
		return errors.New("limit cannot be nil")
	}
	return r.db.WithContext(ctx).Save(limit).Error
}

func (r *GormLimitRepository) UpdateUsedAmount(ctx context.Context, limitID uint, amount float64) error {
	return r.db.WithContext(ctx).
		Model(&entities.CustomerLimit{}).
		Where("id = ?", limitID).
		Update("used_amount", gorm.Expr("used_amount + ?", amount)).
		Error
}

func (r *GormLimitRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.CustomerLimit{}, id).Error
}

func (r *GormLimitRepository) LockForUpdate(ctx context.Context, customerID uint, tenor int) (*entities.CustomerLimit, error) {
	var limit entities.CustomerLimit

	// Use FOR UPDATE clause for pessimistic locking
	err := r.db.WithContext(ctx).
		Set("gorm:query_option", "FOR UPDATE").
		Where("customer_id = ? AND tenor = ?", customerID, tenor).
		First(&limit).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &limit, nil
}
