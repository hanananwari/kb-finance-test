package tests

import (
	"context"
	"errors"
	"kb-finance-test/internal/domain/entities"
	"kb-finance-test/internal/domain/services"
	"kb-finance-test/internal/mocks"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestTransactionServiceValidateTransaction(t *testing.T) {
	testCases := []struct {
		name           string
		req            services.CreateTransactionRequest
		mockSetup      func(*mocks.TransactionRepository, *mocks.CustomerRepository, *mocks.LimitRepository, *mocks.CustomerService)
		expectedError  string
		expectedResult func(*testing.T, error)
	}{
		{
			name: "Success - Valid transaction",
			req: services.CreateTransactionRequest{
				CustomerID:        1,
				Tenor:             3,
				OTR:               100000,
				AdminFee:          10000,
				InstallmentAmount: 36666.67,
				InterestAmount:    5000,
				AssetName:         "Test Product",
				TransactionType:   entities.TransactionTypeWeb,
			},
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository, mockCustomerService *mocks.CustomerService) {
				// Mock customer
				mockCustomer := &entities.Customer{
					ID:       1,
					NIK:      "3201010101010001",
					FullName: "Test Customer",
					IsActive: true,
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(1)).
					Return(mockCustomer, nil).Once()

				// Mock limit
				mockLimit := &entities.CustomerLimit{
					ID:              1,
					CustomerID:      1,
					Tenor:           3,
					LimitAmount:     500000,
					UsedAmount:      100000,
					RemainingAmount: 400000, // Enough for transaction
				}

				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(1), 3).
					Return(mockLimit, nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name: "Failed - Customer not found",
			req: services.CreateTransactionRequest{
				CustomerID:        999,
				Tenor:             3,
				OTR:               100000,
				AdminFee:          10000,
				InstallmentAmount: 36666.67,
				InterestAmount:    5000,
				AssetName:         "Test Product",
				TransactionType:   entities.TransactionTypeWeb,
			},
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository, mockCustomerService *mocks.CustomerService) {
				mockCustomerRepo.On("FindByID", mock.Anything, uint(999)).
					Return((*entities.Customer)(nil), nil).Once()
			},
			expectedError: "customer not found",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "customer not found")
			},
		},
		{
			name: "Failed - Customer inactive",
			req: services.CreateTransactionRequest{
				CustomerID:        2,
				Tenor:             3,
				OTR:               100000,
				AdminFee:          10000,
				InstallmentAmount: 36666.67,
				InterestAmount:    5000,
				AssetName:         "Test Product",
				TransactionType:   entities.TransactionTypeWeb,
			},
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository, mockCustomerService *mocks.CustomerService) {
				mockCustomer := &entities.Customer{
					ID:       2,
					NIK:      "3201010101010002",
					FullName: "Inactive Customer",
					IsActive: false, // Inactive
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(2)).
					Return(mockCustomer, nil).Once()
			},
			expectedError: "customer is inactive",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "customer is inactive")
			},
		},
		{
			name: "Failed - Limit not found for tenor",
			req: services.CreateTransactionRequest{
				CustomerID:        3,
				Tenor:             6, // No limit for this tenor
				OTR:               100000,
				AdminFee:          10000,
				InstallmentAmount: 18333.33,
				InterestAmount:    5000,
				AssetName:         "Test Product",
				TransactionType:   entities.TransactionTypeWeb,
			},
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository, mockCustomerService *mocks.CustomerService) {
				mockCustomer := &entities.Customer{
					ID:       3,
					NIK:      "3201010101010003",
					FullName: "Customer No Limit",
					IsActive: true,
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(3)).
					Return(mockCustomer, nil).Once()

				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(3), 6).
					Return((*entities.CustomerLimit)(nil), nil).Once()
			},
			expectedError: "customer does not have limit for this tenor",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "customer does not have limit for this tenor")
			},
		},
		{
			name: "Failed - Insufficient limit",
			req: services.CreateTransactionRequest{
				CustomerID:        4,
				Tenor:             3,
				OTR:               400000, // Large amount
				AdminFee:          50000,
				InstallmentAmount: 150000,
				InterestAmount:    20000,
				AssetName:         "Expensive Product",
				TransactionType:   entities.TransactionTypeWeb,
			},
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository, mockCustomerService *mocks.CustomerService) {
				mockCustomer := &entities.Customer{
					ID:       4,
					NIK:      "3201010101010004",
					FullName: "Low Limit Customer",
					IsActive: true,
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(4)).
					Return(mockCustomer, nil).Once()

				mockLimit := &entities.CustomerLimit{
					ID:              4,
					CustomerID:      4,
					Tenor:           3,
					LimitAmount:     500000,
					UsedAmount:      400000,
					RemainingAmount: 100000, // Not enough for 450000
				}

				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(4), 3).
					Return(mockLimit, nil).Once()
			},
			expectedError: "insufficient limit",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "insufficient limit")
			},
		},
		{
			name: "Failed - Installment calculation mismatch",
			req: services.CreateTransactionRequest{
				CustomerID:        5,
				Tenor:             3,
				OTR:               100000,
				AdminFee:          10000,
				InstallmentAmount: 50000, // Incorrect calculation
				InterestAmount:    5000,
				AssetName:         "Test Product",
				TransactionType:   entities.TransactionTypeWeb,
			},
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository, mockCustomerService *mocks.CustomerService) {
				mockCustomer := &entities.Customer{
					ID:       5,
					NIK:      "3201010101010005",
					FullName: "Test Customer",
					IsActive: true,
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(5)).
					Return(mockCustomer, nil).Once()

				mockLimit := &entities.CustomerLimit{
					ID:              5,
					CustomerID:      5,
					Tenor:           3,
					LimitAmount:     500000,
					UsedAmount:      0,
					RemainingAmount: 500000,
				}

				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(5), 3).
					Return(mockLimit, nil).Once()
			},
			expectedError: "installment amount calculation mismatch",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "installment amount calculation mismatch")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mocks
			mockTransactionRepo := &mocks.TransactionRepository{}
			mockCustomerRepo := &mocks.CustomerRepository{}
			mockLimitRepo := &mocks.LimitRepository{}
			mockCustomerService := &mocks.CustomerService{}

			// Mock GORM DB
			var mockDB *gorm.DB

			// Setup mock expectations
			if tc.mockSetup != nil {
				tc.mockSetup(mockTransactionRepo, mockCustomerRepo, mockLimitRepo, mockCustomerService)
			}

			// Create service
			transactionService := services.NewTransactionService(
				mockTransactionRepo,
				mockCustomerRepo,
				mockLimitRepo,
				mockCustomerService,
				mockDB,
			)

			// Execute
			ctx := context.Background()
			err := transactionService.ValidateTransaction(ctx, tc.req)

			// Verify
			if tc.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedError)
			}

			if tc.expectedResult != nil {
				tc.expectedResult(t, err)
			}

			// Assert expectations
			mockCustomerRepo.AssertExpectations(t)
			mockLimitRepo.AssertExpectations(t)
		})
	}
}

func TestTransactionServiceGetTransactionByID(t *testing.T) {
	testCases := []struct {
		name           string
		transactionID  uint
		mockSetup      func(*mocks.TransactionRepository)
		expectedError  string
		expectedResult func(*testing.T, *entities.Transaction, error)
	}{
		{
			name:          "Success - Get transaction",
			transactionID: 1,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransaction := &entities.Transaction{
					ID:                1,
					ContractNumber:    "CNTR-20240115-000001",
					CustomerID:        100,
					Tenor:             3,
					OTR:               300000,
					AdminFee:          50000,
					InstallmentAmount: 116666.67,
					InterestAmount:    10000,
					AssetName:         "TV LED 55 inch",
					TransactionType:   entities.TransactionTypeEcommerce,
					Status:            entities.TransactionStatusApproved,
					CreatedAt:         time.Now().Add(-24 * time.Hour),
					UpdatedAt:         time.Now().Add(-1 * time.Hour),
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(1)).
					Return(mockTransaction, nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, transaction *entities.Transaction, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, transaction)
				assert.Equal(t, uint(1), transaction.ID)
				assert.Equal(t, "CNTR-20240115-000001", transaction.ContractNumber)
				assert.Equal(t, entities.TransactionStatusApproved, transaction.Status)
			},
		},
		{
			name:          "Failed - Transaction not found",
			transactionID: 999,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransactionRepo.On("FindByID", mock.Anything, uint(999)).
					Return((*entities.Transaction)(nil), nil).Once()
			},
			expectedError: "transaction not found",
			expectedResult: func(t *testing.T, transaction *entities.Transaction, err error) {
				assert.Error(t, err)
				assert.Nil(t, transaction)
				assert.Contains(t, err.Error(), "transaction not found")
			},
		},
		{
			name:          "Failed - Database error",
			transactionID: 1,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransactionRepo.On("FindByID", mock.Anything, uint(1)).
					Return((*entities.Transaction)(nil), errors.New("database error")).Once()
			},
			expectedError: "database error",
			expectedResult: func(t *testing.T, transaction *entities.Transaction, err error) {
				assert.Error(t, err)
				assert.Nil(t, transaction)
				assert.Contains(t, err.Error(), "database error")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mocks
			mockTransactionRepo := &mocks.TransactionRepository{}
			mockCustomerRepo := &mocks.CustomerRepository{}
			mockLimitRepo := &mocks.LimitRepository{}
			mockCustomerService := &mocks.CustomerService{}

			// Mock GORM DB
			var mockDB *gorm.DB

			// Setup mock expectations
			if tc.mockSetup != nil {
				tc.mockSetup(mockTransactionRepo)
			}

			// Create service
			transactionService := services.NewTransactionService(
				mockTransactionRepo,
				mockCustomerRepo,
				mockLimitRepo,
				mockCustomerService,
				mockDB,
			)

			// Execute
			ctx := context.Background()
			transaction, err := transactionService.GetTransactionByID(ctx, tc.transactionID)

			// Verify
			if tc.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedError)
			}

			if tc.expectedResult != nil {
				tc.expectedResult(t, transaction, err)
			}

			// Assert expectations
			mockTransactionRepo.AssertExpectations(t)
		})
	}
}

func TestTransactionServiceApproveTransaction(t *testing.T) {
	testCases := []struct {
		name           string
		transactionID  uint
		approverID     uint
		mockSetup      func(*mocks.TransactionRepository)
		expectedError  string
		expectedResult func(*testing.T, error)
	}{
		{
			name:          "Success - Approve pending transaction",
			transactionID: 1,
			approverID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransaction := &entities.Transaction{
					ID:     1,
					Status: entities.TransactionStatusPending,
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(1)).
					Return(mockTransaction, nil).Once()

				mockTransactionRepo.On("UpdateStatus", mock.Anything, uint(1),
					entities.TransactionStatusApproved, uintPtr(uint(100))).
					Return(nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:          "Failed - Transaction not found",
			transactionID: 999,
			approverID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransactionRepo.On("FindByID", mock.Anything, uint(999)).
					Return((*entities.Transaction)(nil), nil).Once()
			},
			expectedError: "transaction not found",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "transaction not found")
			},
		},
		{
			name:          "Failed - Already approved",
			transactionID: 2,
			approverID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransaction := &entities.Transaction{
					ID:     2,
					Status: entities.TransactionStatusApproved, // Already approved
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(2)).
					Return(mockTransaction, nil).Once()
			},
			expectedError: "only pending transactions can be approved",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "only pending transactions can be approved")
			},
		},
		{
			name:          "Failed - Already rejected",
			transactionID: 3,
			approverID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransaction := &entities.Transaction{
					ID:     3,
					Status: entities.TransactionStatusRejected, // Already rejected
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(3)).
					Return(mockTransaction, nil).Once()
			},
			expectedError: "only pending transactions can be approved",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "only pending transactions can be approved")
			},
		},
		{
			name:          "Failed - Already completed",
			transactionID: 4,
			approverID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransaction := &entities.Transaction{
					ID:     4,
					Status: entities.TransactionStatusCompleted, // Already completed
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(4)).
					Return(mockTransaction, nil).Once()
			},
			expectedError: "only pending transactions can be approved",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "only pending transactions can be approved")
			},
		},
		{
			name:          "Failed - Update status error",
			transactionID: 5,
			approverID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository) {
				mockTransaction := &entities.Transaction{
					ID:     5,
					Status: entities.TransactionStatusPending,
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(5)).
					Return(mockTransaction, nil).Once()

				mockTransactionRepo.On("UpdateStatus", mock.Anything, uint(5),
					entities.TransactionStatusApproved, uintPtr(uint(100))).
					Return(errors.New("database update failed")).Once()
			},
			expectedError: "database update failed",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mocks
			mockTransactionRepo := &mocks.TransactionRepository{}
			mockCustomerRepo := &mocks.CustomerRepository{}
			mockLimitRepo := &mocks.LimitRepository{}
			mockCustomerService := &mocks.CustomerService{}

			// Mock GORM DB
			var mockDB *gorm.DB

			// Setup mock expectations
			if tc.mockSetup != nil {
				tc.mockSetup(mockTransactionRepo)
			}

			// Create service
			transactionService := services.NewTransactionService(
				mockTransactionRepo,
				mockCustomerRepo,
				mockLimitRepo,
				mockCustomerService,
				mockDB,
			)

			// Execute
			ctx := context.Background()
			err := transactionService.ApproveTransaction(ctx, tc.transactionID, tc.approverID)

			// Verify
			if tc.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedError)
			}

			if tc.expectedResult != nil {
				tc.expectedResult(t, err)
			}

			// Assert expectations
			mockTransactionRepo.AssertExpectations(t)
		})
	}
}

func TestTransactionServiceRejectTransaction(t *testing.T) {
	testCases := []struct {
		name           string
		transactionID  uint
		rejectorID     uint
		mockSetup      func(*mocks.TransactionRepository, *mocks.LimitRepository)
		expectedError  string
		expectedResult func(*testing.T, error)
	}{
		{
			name:          "Success - Reject pending transaction",
			transactionID: 1,
			rejectorID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockLimitRepo *mocks.LimitRepository) {
				mockTransaction := &entities.Transaction{
					ID:         1,
					CustomerID: 200,
					Tenor:      3,
					OTR:        100000,
					AdminFee:   10000,
					Status:     entities.TransactionStatusPending,
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(1)).
					Return(mockTransaction, nil).Once()

				// Mock limit to return used amount
				mockLimit := &entities.CustomerLimit{
					ID:         10,
					CustomerID: 200,
					Tenor:      3,
					UsedAmount: 50000,
				}

				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(200), 3).
					Return(mockLimit, nil).Once()

				// Return used amount
				mockLimitRepo.On("UpdateUsedAmount", mock.Anything, uint(10), -110000.0).
					Return(nil).Once()

				mockTransactionRepo.On("UpdateStatus", mock.Anything, uint(1),
					entities.TransactionStatusRejected, uintPtr(uint(100))).
					Return(nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:          "Success - Reject transaction, limit not found (skip return)",
			transactionID: 2,
			rejectorID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockLimitRepo *mocks.LimitRepository) {
				mockTransaction := &entities.Transaction{
					ID:         2,
					CustomerID: 201,
					Tenor:      6,
					OTR:        100000,
					AdminFee:   10000,
					Status:     entities.TransactionStatusPending,
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(2)).
					Return(mockTransaction, nil).Once()

				// Limit not found
				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(201), 6).
					Return((*entities.CustomerLimit)(nil), nil).Once()

				// Still update status
				mockTransactionRepo.On("UpdateStatus", mock.Anything, uint(2),
					entities.TransactionStatusRejected, uintPtr(uint(100))).
					Return(nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:          "Failed - Transaction not found",
			transactionID: 999,
			rejectorID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockLimitRepo *mocks.LimitRepository) {
				mockTransactionRepo.On("FindByID", mock.Anything, uint(999)).
					Return((*entities.Transaction)(nil), nil).Once()
			},
			expectedError: "transaction not found",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "transaction not found")
			},
		},
		{
			name:          "Failed - Already approved",
			transactionID: 3,
			rejectorID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockLimitRepo *mocks.LimitRepository) {
				mockTransaction := &entities.Transaction{
					ID:     3,
					Status: entities.TransactionStatusApproved, // Already approved
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(3)).
					Return(mockTransaction, nil).Once()
			},
			expectedError: "only pending transactions can be rejected",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "only pending transactions can be rejected")
			},
		},
		{
			name:          "Failed - Return limit error",
			transactionID: 4,
			rejectorID:    100,
			mockSetup: func(mockTransactionRepo *mocks.TransactionRepository, mockLimitRepo *mocks.LimitRepository) {
				mockTransaction := &entities.Transaction{
					ID:         4,
					CustomerID: 202,
					Tenor:      3,
					OTR:        100000,
					AdminFee:   10000,
					Status:     entities.TransactionStatusPending,
				}

				mockTransactionRepo.On("FindByID", mock.Anything, uint(4)).
					Return(mockTransaction, nil).Once()

				mockLimit := &entities.CustomerLimit{
					ID:         20,
					CustomerID: 202,
					Tenor:      3,
					UsedAmount: 50000,
				}

				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(202), 3).
					Return(mockLimit, nil).Once()

				// Return used amount fails
				mockLimitRepo.On("UpdateUsedAmount", mock.Anything, uint(20), -110000.0).
					Return(errors.New("limit update failed")).Once()
			},
			expectedError: "failed to return limit",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "failed to return limit")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mocks
			mockTransactionRepo := &mocks.TransactionRepository{}
			mockCustomerRepo := &mocks.CustomerRepository{}
			mockLimitRepo := &mocks.LimitRepository{}
			mockCustomerService := &mocks.CustomerService{}

			// Mock GORM DB
			var mockDB *gorm.DB

			// Setup mock expectations
			if tc.mockSetup != nil {
				tc.mockSetup(mockTransactionRepo, mockLimitRepo)
			}

			// Create service
			transactionService := services.NewTransactionService(
				mockTransactionRepo,
				mockCustomerRepo,
				mockLimitRepo,
				mockCustomerService,
				mockDB,
			)

			// Execute
			ctx := context.Background()
			err := transactionService.RejectTransaction(ctx, tc.transactionID, tc.rejectorID)

			// Verify
			if tc.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedError)
			}

			if tc.expectedResult != nil {
				tc.expectedResult(t, err)
			}

			// Assert expectations
			mockTransactionRepo.AssertExpectations(t)
			mockLimitRepo.AssertExpectations(t)
		})
	}
}
