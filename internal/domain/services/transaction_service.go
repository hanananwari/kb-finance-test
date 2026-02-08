package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"kb-finance-test/internal/domain/entities"
	"kb-finance-test/internal/domain/repositories"
	"sync"
	"time"

	"gorm.io/gorm"
)

type TransactionService interface {
	CreateTransaction(ctx context.Context, req CreateTransactionRequest, userID uint) (*entities.Transaction, error)
	GetTransactionByID(ctx context.Context, id uint) (*entities.Transaction, error)
	GetTransactions(ctx context.Context, req ListTransactionsRequest) (*ListTransactionsResponse, error)
	ApproveTransaction(ctx context.Context, id uint, approverID uint) error
	RejectTransaction(ctx context.Context, id uint, rejectorID uint) error
	GetCustomerTransactions(ctx context.Context, customerID uint, limit, offset int) (*CustomerTransactionsResponse, error)
	BatchCreateTransactions(ctx context.Context, requests []CreateTransactionRequest, userID uint, maxWorkers int) (*BatchTransactionResponse, error)
	ValidateTransaction(ctx context.Context, req CreateTransactionRequest) error
}

type transactionService struct {
	transactionRepo repositories.TransactionRepository
	customerRepo    repositories.CustomerRepository
	limitRepo       repositories.LimitRepository
	customerService CustomerService
	db              *gorm.DB
	mu              sync.Mutex
}

func NewTransactionService(
	transactionRepo repositories.TransactionRepository,
	customerRepo repositories.CustomerRepository,
	limitRepo repositories.LimitRepository,
	customerService CustomerService,
	db *gorm.DB,
) TransactionService {
	return &transactionService{
		transactionRepo: transactionRepo,
		customerRepo:    customerRepo,
		limitRepo:       limitRepo,
		customerService: customerService,
		db:              db,
	}
}

type CreateTransactionRequest struct {
	CustomerID        uint                     `json:"customer_id" binding:"required"`
	Tenor             int                      `json:"tenor" binding:"required,oneof=1 2 3 6"`
	OTR               float64                  `json:"otr" binding:"required,min=0"`
	AdminFee          float64                  `json:"admin_fee" binding:"required,min=0"`
	InstallmentAmount float64                  `json:"installment_amount" binding:"required,min=0"`
	InterestAmount    float64                  `json:"interest_amount" binding:"required,min=0"`
	AssetName         string                   `json:"asset_name" binding:"required"`
	TransactionType   entities.TransactionType `json:"transaction_type" binding:"required,oneof=ecommerce web dealer"`
}

func (s *transactionService) CreateTransaction(ctx context.Context, req CreateTransactionRequest, userID uint) (*entities.Transaction, error) {
	// Validate customer
	if err := s.customerService.ValidateCustomer(ctx, req.CustomerID); err != nil {
		return nil, err
	}

	// Validate transaction
	if err := s.ValidateTransaction(ctx, req); err != nil {
		return nil, err
	}

	var transaction *entities.Transaction

	// Use database transaction with Serializable isolation level
	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		// Get GORM transaction from transaction repository
		limitRepo := repositories.NewGormLimitRepository(tx)

		// Pessimistic locking: Lock customer limit row
		limit, err := limitRepo.LockForUpdate(ctx, req.CustomerID, req.Tenor)
		if err != nil {
			return fmt.Errorf("database error: %v", err)
		}
		if limit == nil {
			return errors.New("limit not found or customer does not exist")
		}

		// Validate limit
		totalAmount := req.OTR + req.AdminFee
		if limit.RemainingAmount < totalAmount {
			return fmt.Errorf("insufficient limit. Remaining: %.2f, Needed: %.2f",
				limit.RemainingAmount, totalAmount)
		}

		// Validate installment calculation
		expectedInstallment := (req.OTR + req.AdminFee + req.InterestAmount) / float64(req.Tenor)
		if req.InstallmentAmount < expectedInstallment*0.95 || req.InstallmentAmount > expectedInstallment*1.05 {
			return errors.New("installment amount calculation mismatch")
		}

		// Generate contract number
		contractNumber := generateContractNumber()

		// Create transaction
		transaction = &entities.Transaction{
			ContractNumber:    contractNumber,
			CustomerID:        req.CustomerID,
			Tenor:             req.Tenor,
			OTR:               req.OTR,
			AdminFee:          req.AdminFee,
			InstallmentAmount: req.InstallmentAmount,
			InterestAmount:    req.InterestAmount,
			AssetName:         req.AssetName,
			TransactionType:   req.TransactionType,
			Status:            entities.TransactionStatusPending,
			CreatedBy:         &userID,
		}

		// Create transaction using transaction repo with transaction context
		txRepo := repositories.NewGormTransactionRepository(tx)
		if err := txRepo.Create(ctx, transaction); err != nil {
			return err
		}

		// Update used amount with atomic operation
		if err := tx.Model(&entities.CustomerLimit{}).
			Where("id = ?", limit.ID).
			Update("used_amount", gorm.Expr("used_amount + ?", totalAmount)).
			Error; err != nil {
			return err
		}

		return nil
	}, &sql.TxOptions{Isolation: sql.LevelSerializable})

	if txErr != nil {
		return nil, txErr
	}

	return transaction, nil
}

func (s *transactionService) GetTransactionByID(ctx context.Context, id uint) (*entities.Transaction, error) {
	transaction, err := s.transactionRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("database error: %v", err)
	}

	if transaction == nil {
		return nil, errors.New("transaction not found")
	}
	return transaction, nil
}

type ListTransactionsRequest struct {
	Limit           int                      `form:"limit,default=10" binding:"min=1,max=100"`
	Offset          int                      `form:"offset,default=0" binding:"min=0"`
	Status          string                   `form:"status"`
	CustomerID      uint                     `form:"customer_id"`
	TransactionType entities.TransactionType `form:"transaction_type"`
	Search          string                   `form:"search"`
}

type ListTransactionsResponse struct {
	Transactions []*entities.Transaction `json:"transactions"`
	Total        int64                   `json:"total"`
	Limit        int                     `json:"limit"`
	Offset       int                     `json:"offset"`
}

func (s *transactionService) GetTransactions(ctx context.Context, req ListTransactionsRequest) (*ListTransactionsResponse, error) {
	// Build filters
	filters := make(map[string]interface{})
	if req.Status != "" {
		filters["status"] = req.Status
	}
	if req.CustomerID > 0 {
		filters["customer_id"] = req.CustomerID
	}
	if req.TransactionType != "" {
		filters["transaction_type"] = req.TransactionType
	}
	if req.Search != "" {
		filters["search"] = req.Search
	}

	// Get transactions
	transactions, err := s.transactionRepo.List(ctx, req.Limit, req.Offset, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %v", err)
	}

	// Get total count
	total, err := s.transactionRepo.Count(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %v", err)
	}

	return &ListTransactionsResponse{
		Transactions: transactions,
		Total:        total,
		Limit:        req.Limit,
		Offset:       req.Offset,
	}, nil
}

func (s *transactionService) ApproveTransaction(ctx context.Context, id uint, approverID uint) error {
	// Get transaction
	transaction, err := s.transactionRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if transaction == nil {
		return errors.New("transaction not found")
	}

	// Validate status
	if transaction.Status != entities.TransactionStatusPending {
		return errors.New("only pending transactions can be approved")
	}

	// Update status
	return s.transactionRepo.UpdateStatus(ctx, id, entities.TransactionStatusApproved, &approverID)
}

func (s *transactionService) RejectTransaction(ctx context.Context, id uint, rejectorID uint) error {
	// Get transaction
	transaction, err := s.transactionRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if transaction == nil {
		return errors.New("transaction not found")
	}

	// Validate status
	if transaction.Status != entities.TransactionStatusPending {
		return errors.New("only pending transactions can be rejected")
	}

	// Get limit to return used amount
	limit, err := s.limitRepo.FindByCustomerIDAndTenor(ctx, transaction.CustomerID, transaction.Tenor)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if limit != nil {
		// Return used amount
		totalAmount := transaction.OTR + transaction.AdminFee
		if err := s.limitRepo.UpdateUsedAmount(ctx, limit.ID, -totalAmount); err != nil {
			return fmt.Errorf("failed to return limit: %v", err)
		}
	}

	// Update status
	return s.transactionRepo.UpdateStatus(ctx, id, entities.TransactionStatusRejected, &rejectorID)
}

type CustomerTransactionsResponse struct {
	Transactions []*entities.Transaction `json:"transactions"`
	Total        int64                   `json:"total"`
	Limit        int                     `json:"limit"`
	Offset       int                     `json:"offset"`
}

func (s *transactionService) GetCustomerTransactions(ctx context.Context, customerID uint, limit, offset int) (*CustomerTransactionsResponse, error) {
	// Validate customer exists
	if _, err := s.customerRepo.FindByID(ctx, customerID); err != nil {
		return nil, fmt.Errorf("database error: %v", err)
	}

	// Get transactions
	transactions, err := s.transactionRepo.FindByCustomerID(ctx, customerID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer transactions: %v", err)
	}

	// Get total count
	total, err := s.transactionRepo.CountByCustomerID(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %v", err)
	}

	return &CustomerTransactionsResponse{
		Transactions: transactions,
		Total:        total,
		Limit:        limit,
		Offset:       offset,
	}, nil
}

type BatchTransactionResponse struct {
	SuccessCount int                     `json:"success_count"`
	ErrorCount   int                     `json:"error_count"`
	Transactions []*entities.Transaction `json:"transactions"`
	Errors       []string                `json:"errors,omitempty"`
}

func (s *transactionService) BatchCreateTransactions(
	ctx context.Context,
	requests []CreateTransactionRequest,
	userID uint,
	maxWorkers int,
) (*BatchTransactionResponse, error) {
	var (
		transactions []*entities.Transaction
		errors       []string
		mu           sync.Mutex
		wg           sync.WaitGroup
	)

	// Create worker pool
	jobs := make(chan CreateTransactionRequest, len(requests))
	results := make(chan struct {
		transaction *entities.Transaction
		err         error
	}, len(requests))

	// Start workers
	for w := 1; w <= maxWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for req := range jobs {
				// Use context with timeout for each transaction
				ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
				transaction, err := s.CreateTransaction(ctx, req, userID)
				cancel()

				results <- struct {
					transaction *entities.Transaction
					err         error
				}{transaction, err}
			}
		}(w)
	}

	// Send jobs
	for _, req := range requests {
		jobs <- req
	}
	close(jobs)

	// Wait for workers to finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		mu.Lock()
		if result.err != nil {
			errors = append(errors, result.err.Error())
		} else if result.transaction != nil {
			transactions = append(transactions, result.transaction)
		}
		mu.Unlock()
	}

	return &BatchTransactionResponse{
		SuccessCount: len(transactions),
		ErrorCount:   len(errors),
		Transactions: transactions,
		Errors:       errors,
	}, nil
}

func (s *transactionService) ValidateTransaction(ctx context.Context, req CreateTransactionRequest) error {
	// Validate customer exists and is active
	customer, err := s.customerRepo.FindByID(ctx, req.CustomerID)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if customer == nil {
		return errors.New("customer not found")
	}

	if !customer.IsActive {
		return errors.New("customer is inactive")
	}

	// Validate limit exists
	limit, err := s.limitRepo.FindByCustomerIDAndTenor(ctx, req.CustomerID, req.Tenor)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if limit == nil {
		return errors.New("customer does not have limit for this tenor")
	}

	// Validate amount against limit
	totalAmount := req.OTR + req.AdminFee
	if totalAmount > limit.RemainingAmount {
		return fmt.Errorf("insufficient limit. Available: %.2f, Required: %.2f",
			limit.RemainingAmount, totalAmount)
	}

	// Validate installment calculation
	expectedInstallment := (req.OTR + req.AdminFee + req.InterestAmount) / float64(req.Tenor)
	if req.InstallmentAmount < expectedInstallment*0.95 || req.InstallmentAmount > expectedInstallment*1.05 {
		return errors.New("installment amount calculation mismatch")
	}

	// Additional business validations can be added here

	return nil
}

func generateContractNumber() string {
	return fmt.Sprintf("CNTR-%s-%06d",
		time.Now().Format("20060102"),
		time.Now().UnixNano()%1000000)
}
