package repositories

import (
	"context"
	"errors"
	"fmt"
	"kb-finance-test/internal/domain/entities"

	"gorm.io/gorm"
)

// CustomerRepository interface
type CustomerRepository interface {
	Create(ctx context.Context, customer *entities.Customer) error
	FindByID(ctx context.Context, id uint) (*entities.Customer, error)
	FindByNIK(ctx context.Context, nik string) (*entities.Customer, error)
	Update(ctx context.Context, customer *entities.Customer) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, limit, offset int, filters map[string]interface{}) ([]*entities.Customer, error)
	Count(ctx context.Context, filters map[string]interface{}) (int64, error)
}

// GormCustomerRepository implementation
type GormCustomerRepository struct {
	db *gorm.DB
}

func NewGormCustomerRepository(db *gorm.DB) CustomerRepository {
	return &GormCustomerRepository{db: db}
}

func (r *GormCustomerRepository) Create(ctx context.Context, customer *entities.Customer) error {
	if customer == nil {
		return errors.New("customer cannot be nil")
	}
	return r.db.WithContext(ctx).Create(customer).Error
}

func (r *GormCustomerRepository) FindByID(ctx context.Context, id uint) (*entities.Customer, error) {
	var customer entities.Customer
	err := r.db.WithContext(ctx).
		Preload("Limits").
		First(&customer, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &customer, nil
}

func (r *GormCustomerRepository) FindByNIK(ctx context.Context, nik string) (*entities.Customer, error) {
	var customer entities.Customer
	err := r.db.WithContext(ctx).Where("nik = ?", nik).First(&customer).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &customer, nil
}

func (r *GormCustomerRepository) Update(ctx context.Context, customer *entities.Customer) error {
	if customer == nil {
		return errors.New("customer cannot be nil")
	}
	return r.db.WithContext(ctx).Save(customer).Error
}

func (r *GormCustomerRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.Customer{}, id).Error
}

func (r *GormCustomerRepository) List(ctx context.Context, limit, offset int, filters map[string]interface{}) ([]*entities.Customer, error) {
	var customers []*entities.Customer
	query := r.db.WithContext(ctx).Model(&entities.Customer{})

	// Apply filters
	for key, value := range filters {
		if key == "search" {
			query = query.Where("full_name LIKE ? OR legal_name LIKE ? OR nik LIKE ?",
				fmt.Sprintf("%%%s%%", value),
				fmt.Sprintf("%%%s%%", value),
				fmt.Sprintf("%%%s%%", value))
		} else if key == "is_active" {
			query = query.Where("is_active = ?", value)
		} else {
			query = query.Where(fmt.Sprintf("%s = ?", key), value)
		}
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Preload("Limits").
		Find(&customers).Error
	if err != nil {
		return nil, err
	}
	return customers, nil
}

func (r *GormCustomerRepository) Count(ctx context.Context, filters map[string]interface{}) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&entities.Customer{})

	// Apply filters
	for key, value := range filters {
		if key == "search" {
			query = query.Where("full_name LIKE ? OR legal_name LIKE ? OR nik LIKE ?",
				fmt.Sprintf("%%%s%%", value),
				fmt.Sprintf("%%%s%%", value),
				fmt.Sprintf("%%%s%%", value))
		} else if key == "is_active" {
			query = query.Where("is_active = ?", value)
		} else {
			query = query.Where(fmt.Sprintf("%s = ?", key), value)
		}
	}

	err := query.Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}
