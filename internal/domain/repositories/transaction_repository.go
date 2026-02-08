package repositories

import (
	"context"
	"errors"
	"fmt"
	"kb-finance-test/internal/domain/entities"

	"gorm.io/gorm"
)

// TransactionRepository interface
type TransactionRepository interface {
	Create(ctx context.Context, transaction *entities.Transaction) error
	FindByID(ctx context.Context, id uint) (*entities.Transaction, error)
	FindByContractNumber(ctx context.Context, contractNumber string) (*entities.Transaction, error)
	FindByCustomerID(ctx context.Context, customerID uint, limit, offset int) ([]*entities.Transaction, error)
	List(ctx context.Context, limit, offset int, filters map[string]interface{}) ([]*entities.Transaction, error)
	Update(ctx context.Context, transaction *entities.Transaction) error
	UpdateStatus(ctx context.Context, id uint, status entities.TransactionStatus, approvedBy *uint) error
	Delete(ctx context.Context, id uint) error
	Count(ctx context.Context, filters map[string]interface{}) (int64, error)
	CountByCustomerID(ctx context.Context, customerID uint) (int64, error)
}

// GormTransactionRepository implementation
type GormTransactionRepository struct {
	db *gorm.DB
}

func NewGormTransactionRepository(db *gorm.DB) TransactionRepository {
	return &GormTransactionRepository{db: db}
}

func (r *GormTransactionRepository) Create(ctx context.Context, transaction *entities.Transaction) error {
	if transaction == nil {
		return errors.New("transaction cannot be nil")
	}
	return r.db.WithContext(ctx).Create(transaction).Error
}

func (r *GormTransactionRepository) FindByID(ctx context.Context, id uint) (*entities.Transaction, error) {
	var transaction entities.Transaction
	err := r.db.WithContext(ctx).
		Preload("Customer").
		Preload("Creator").
		Preload("Approver").
		First(&transaction, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &transaction, nil
}

func (r *GormTransactionRepository) FindByContractNumber(ctx context.Context, contractNumber string) (*entities.Transaction, error) {
	var transaction entities.Transaction
	err := r.db.WithContext(ctx).
		Where("contract_number = ?", contractNumber).
		First(&transaction).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &transaction, nil
}

func (r *GormTransactionRepository) FindByCustomerID(ctx context.Context, customerID uint, limit, offset int) ([]*entities.Transaction, error) {
	var transactions []*entities.Transaction
	err := r.db.WithContext(ctx).
		Where("customer_id = ?", customerID).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Preload("Creator").
		Preload("Approver").
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

func (r *GormTransactionRepository) List(ctx context.Context, limit, offset int, filters map[string]interface{}) ([]*entities.Transaction, error) {
	var transactions []*entities.Transaction
	query := r.db.WithContext(ctx).Model(&entities.Transaction{})

	// Apply filters
	for key, value := range filters {
		if key == "status" {
			query = query.Where("status = ?", value)
		} else if key == "customer_id" {
			query = query.Where("customer_id = ?", value)
		} else if key == "transaction_type" {
			query = query.Where("transaction_type = ?", value)
		} else if key == "search" {
			query = query.Where("contract_number LIKE ? OR asset_name LIKE ?",
				fmt.Sprintf("%%%s%%", value),
				fmt.Sprintf("%%%s%%", value))
		} else if key == "date_from" {
			query = query.Where("created_at >= ?", value)
		} else if key == "date_to" {
			query = query.Where("created_at <= ?", value)
		} else {
			query = query.Where(fmt.Sprintf("%s = ?", key), value)
		}
	}

	err := query.Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Preload("Customer").
		Preload("Creator").
		Preload("Approver").
		Find(&transactions).Error
	if err != nil {
		return nil, err
	}
	return transactions, nil
}

func (r *GormTransactionRepository) Update(ctx context.Context, transaction *entities.Transaction) error {
	if transaction == nil {
		return errors.New("transaction cannot be nil")
	}
	return r.db.WithContext(ctx).Save(transaction).Error
}

func (r *GormTransactionRepository) UpdateStatus(ctx context.Context, id uint, status entities.TransactionStatus, approvedBy *uint) error {
	updates := map[string]interface{}{
		"status":      status,
		"approved_by": approvedBy,
	}

	return r.db.WithContext(ctx).
		Model(&entities.Transaction{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (r *GormTransactionRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.Transaction{}, id).Error
}

func (r *GormTransactionRepository) Count(ctx context.Context, filters map[string]interface{}) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&entities.Transaction{})

	// Apply filters
	for key, value := range filters {
		if key == "status" {
			query = query.Where("status = ?", value)
		} else if key == "customer_id" {
			query = query.Where("customer_id = ?", value)
		} else if key == "transaction_type" {
			query = query.Where("transaction_type = ?", value)
		} else if key == "search" {
			query = query.Where("contract_number LIKE ? OR asset_name LIKE ?",
				fmt.Sprintf("%%%s%%", value),
				fmt.Sprintf("%%%s%%", value))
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

func (r *GormTransactionRepository) CountByCustomerID(ctx context.Context, customerID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entities.Transaction{}).
		Where("customer_id = ?", customerID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}
