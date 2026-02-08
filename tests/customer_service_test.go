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
)

func TestCustomerServiceCreateCustomer(t *testing.T) {
	testCases := []struct {
		name           string
		req            services.CreateCustomerRequest
		mockSetup      func(*mocks.CustomerRepository, *mocks.LimitRepository)
		expectedError  string
		expectedResult func(*testing.T, *entities.Customer, error)
	}{
		{
			name: "Success - Create new customer",
			req: services.CreateCustomerRequest{
				NIK:            "3201010101010001",
				FullName:       "Budi Santoso",
				LegalName:      "BUDI SANTOSO",
				BirthPlace:     "Jakarta",
				BirthDate:      time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
				Salary:         10000000,
				KTPPhotoURL:    "https://storage.example.com/ktp/budi.jpg",
				SelfiePhotoURL: "https://storage.example.com/selfie/budi.jpg",
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				// NIK tidak ada
				mockCustomerRepo.On("FindByNIK", mock.Anything, "3201010101010001").
					Return((*entities.Customer)(nil), nil).Once()

				// Create customer success
				mockCustomerRepo.On("Create", mock.Anything, mock.MatchedBy(func(customer *entities.Customer) bool {
					return customer.NIK == "3201010101010001" &&
						customer.FullName == "Budi Santoso" &&
						customer.Salary == 10000000
				})).Return(nil).Once()

				// Create default limits (4 tenors)
				mockLimitRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Times(4)
			},
			expectedError: "",
			expectedResult: func(t *testing.T, customer *entities.Customer, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, customer)
				assert.Equal(t, "3201010101010001", customer.NIK)
				assert.Equal(t, "Budi Santoso", customer.FullName)
				assert.Equal(t, "BUDI SANTOSO", customer.LegalName)
				assert.Equal(t, 10000000.0, customer.Salary)
				assert.True(t, customer.IsActive)
			},
		},
		{
			name: "Failed - Duplicate NIK",
			req: services.CreateCustomerRequest{
				NIK:            "3201010101010001",
				FullName:       "Budi Santoso",
				LegalName:      "BUDI SANTOSO",
				BirthPlace:     "Jakarta",
				BirthDate:      time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
				Salary:         10000000,
				KTPPhotoURL:    "https://storage.example.com/ktp/budi.jpg",
				SelfiePhotoURL: "https://storage.example.com/selfie/budi.jpg",
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				// NIK sudah ada
				existingCustomer := &entities.Customer{
					ID:       1,
					NIK:      "3201010101010001",
					FullName: "Existing Customer",
				}
				mockCustomerRepo.On("FindByNIK", mock.Anything, "3201010101010001").
					Return(existingCustomer, nil).Once()
			},
			expectedError: "customer with this NIK already exists",
			expectedResult: func(t *testing.T, customer *entities.Customer, err error) {
				assert.Error(t, err)
				assert.Nil(t, customer)
			},
		},
		{
			name: "Failed - Underage customer (age < 21)",
			req: services.CreateCustomerRequest{
				NIK:            "3201010101010002",
				FullName:       "Young Customer",
				LegalName:      "YOUNG CUSTOMER",
				BirthPlace:     "Jakarta",
				BirthDate:      time.Now().AddDate(-20, 0, 0), // 20 years old
				Salary:         5000000,
				KTPPhotoURL:    "https://storage.example.com/ktp/young.jpg",
				SelfiePhotoURL: "https://storage.example.com/selfie/young.jpg",
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				// NIK tidak ada
				mockCustomerRepo.On("FindByNIK", mock.Anything, "3201010101010002").
					Return((*entities.Customer)(nil), nil).Once()
			},
			expectedError: "customer must be at least 21 years old",
			expectedResult: func(t *testing.T, customer *entities.Customer, err error) {
				assert.Error(t, err)
				assert.Nil(t, customer)
			},
		},
		{
			name: "Failed - Zero salary",
			req: services.CreateCustomerRequest{
				NIK:            "3201010101010003",
				FullName:       "Zero Salary Customer",
				LegalName:      "ZERO SALARY CUSTOMER",
				BirthPlace:     "Jakarta",
				BirthDate:      time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
				Salary:         0, // Zero salary
				KTPPhotoURL:    "https://storage.example.com/ktp/zero.jpg",
				SelfiePhotoURL: "https://storage.example.com/selfie/zero.jpg",
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				mockCustomerRepo.On("FindByNIK", mock.Anything, "3201010101010003").
					Return((*entities.Customer)(nil), nil).Once()
			},
			expectedError: "salary must be greater than 0",
			expectedResult: func(t *testing.T, customer *entities.Customer, err error) {
				assert.Error(t, err)
				assert.Nil(t, customer)
			},
		},
		{
			name: "Failed - Create limits fails (rollback)",
			req: services.CreateCustomerRequest{
				NIK:            "3201010101010004",
				FullName:       "Rollback Customer",
				LegalName:      "ROLLBACK CUSTOMER",
				BirthPlace:     "Jakarta",
				BirthDate:      time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
				Salary:         8000000,
				KTPPhotoURL:    "https://storage.example.com/ktp/rollback.jpg",
				SelfiePhotoURL: "https://storage.example.com/selfie/rollback.jpg",
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				// NIK tidak ada
				mockCustomerRepo.On("FindByNIK", mock.Anything, "3201010101010004").
					Return((*entities.Customer)(nil), nil).Once()

				// Create customer success
				mockCustomerRepo.On("Create", mock.Anything, mock.Anything).
					Return(nil).Once()

				// Create first limit success
				mockLimitRepo.On("Create", mock.Anything, mock.Anything).
					Return(nil).Once()

				// Create second limit fails
				mockLimitRepo.On("Create", mock.Anything, mock.Anything).
					Return(errors.New("database error")).Once()

				// Rollback - delete customer
				mockCustomerRepo.On("Delete", mock.Anything, mock.Anything).
					Return(nil).Once()
			},
			expectedError: "failed to create default limits",
			expectedResult: func(t *testing.T, customer *entities.Customer, err error) {
				assert.Error(t, err)
				assert.Nil(t, customer)
				assert.Contains(t, err.Error(), "failed to create default limits")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mocks
			mockCustomerRepo := &mocks.CustomerRepository{}
			mockLimitRepo := &mocks.LimitRepository{}

			// Setup mock expectations
			if tc.mockSetup != nil {
				tc.mockSetup(mockCustomerRepo, mockLimitRepo)
			}

			// Create service
			customerService := services.NewCustomerService(mockCustomerRepo, mockLimitRepo)

			// Execute
			ctx := context.Background()
			customer, err := customerService.CreateCustomer(ctx, tc.req)

			// Verify
			if tc.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedError)
			}

			if tc.expectedResult != nil {
				tc.expectedResult(t, customer, err)
			}

			// Assert all expectations were met
			mockCustomerRepo.AssertExpectations(t)
			mockLimitRepo.AssertExpectations(t)
		})
	}
}

func TestCustomerServiceGetCustomerByID(t *testing.T) {
	testCases := []struct {
		name           string
		customerID     uint
		mockSetup      func(*mocks.CustomerRepository, *mocks.LimitRepository)
		expectedError  string
		expectedResult func(*testing.T, *services.CustomerDetailResponse, error)
	}{
		{
			name:       "Success - Get customer with limits",
			customerID: 1,
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				// Mock customer
				mockCustomer := &entities.Customer{
					ID:             1,
					NIK:            "3201010101010001",
					FullName:       "Budi Santoso",
					LegalName:      "BUDI SANTOSO",
					BirthPlace:     "Jakarta",
					BirthDate:      time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
					Salary:         10000000,
					KTPPhotoURL:    "https://storage.example.com/ktp/budi.jpg",
					SelfiePhotoURL: "https://storage.example.com/selfie/budi.jpg",
					IsActive:       true,
					CreatedAt:      time.Now().Add(-7 * 24 * time.Hour),
					UpdatedAt:      time.Now().Add(-1 * time.Hour),
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(1)).
					Return(mockCustomer, nil).Once()

				// Mock limits
				mockLimits := []*entities.CustomerLimit{
					{
						ID:              1,
						CustomerID:      1,
						Tenor:           1,
						LimitAmount:     1000000,
						UsedAmount:      200000,
						RemainingAmount: 800000,
						CreatedAt:       time.Now().Add(-24 * time.Hour),
						UpdatedAt:       time.Now().Add(-1 * time.Hour),
					},
					{
						ID:              2,
						CustomerID:      1,
						Tenor:           3,
						LimitAmount:     3000000,
						UsedAmount:      500000,
						RemainingAmount: 2500000,
						CreatedAt:       time.Now().Add(-24 * time.Hour),
						UpdatedAt:       time.Now().Add(-1 * time.Hour),
					},
				}

				mockLimitRepo.On("FindByCustomerID", mock.Anything, uint(1)).
					Return(mockLimits, nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, customer *services.CustomerDetailResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, customer)
				assert.Equal(t, uint(1), customer.ID)
				assert.Equal(t, "3201010101010001", customer.NIK)
				assert.Equal(t, "Budi Santoso", customer.FullName)
				assert.Equal(t, 2, len(customer.Limits))
				assert.True(t, customer.IsActive)
			},
		},
		{
			name:       "Failed - Customer not found",
			customerID: 999,
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				mockCustomerRepo.On("FindByID", mock.Anything, uint(999)).
					Return((*entities.Customer)(nil), nil).Once()
			},
			expectedError: "customer not found",
			expectedResult: func(t *testing.T, customer *services.CustomerDetailResponse, err error) {
				assert.Error(t, err)
				assert.Nil(t, customer)
			},
		},
		{
			name:       "Failed - Database error",
			customerID: 1,
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				mockCustomerRepo.On("FindByID", mock.Anything, uint(1)).
					Return((*entities.Customer)(nil), errors.New("database error")).Once()
			},
			expectedError: "database error",
			expectedResult: func(t *testing.T, customer *services.CustomerDetailResponse, err error) {
				assert.Error(t, err)
				assert.Nil(t, customer)
			},
		},
		{
			name:       "Failed - Get limits error",
			customerID: 1,
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				mockCustomer := &entities.Customer{
					ID:  1,
					NIK: "3201010101010001",
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(1)).
					Return(mockCustomer, nil).Once()

				mockLimitRepo.On("FindByCustomerID", mock.Anything, uint(1)).
					Return([]*entities.CustomerLimit{}, errors.New("limits query failed")).Once()
			},
			expectedError: "failed to get customer limits",
			expectedResult: func(t *testing.T, customer *services.CustomerDetailResponse, err error) {
				assert.Error(t, err)
				assert.Nil(t, customer)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mocks
			mockCustomerRepo := &mocks.CustomerRepository{}
			mockLimitRepo := &mocks.LimitRepository{}

			// Setup mock expectations
			if tc.mockSetup != nil {
				tc.mockSetup(mockCustomerRepo, mockLimitRepo)
			}

			// Create service
			customerService := services.NewCustomerService(mockCustomerRepo, mockLimitRepo)

			// Execute
			ctx := context.Background()
			customer, err := customerService.GetCustomerByID(ctx, tc.customerID)

			// Verify
			if tc.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedError)
			}

			if tc.expectedResult != nil {
				tc.expectedResult(t, customer, err)
			}

			// Assert expectations
			mockCustomerRepo.AssertExpectations(t)
			if tc.name != "Failed - Customer not found" && tc.name != "Failed - Database error" {
				mockLimitRepo.AssertExpectations(t)
			}
		})
	}
}

func TestCustomerServiceUpdateCustomer(t *testing.T) {
	testCases := []struct {
		name           string
		customerID     uint
		req            services.UpdateCustomerRequest
		mockSetup      func(*mocks.CustomerRepository)
		expectedError  string
		expectedResult func(*testing.T, error)
	}{
		{
			name:       "Success - Update full name",
			customerID: 1,
			req: services.UpdateCustomerRequest{
				FullName: "Budi Santoso Updated",
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository) {
				mockCustomer := &entities.Customer{
					ID:        1,
					NIK:       "3201010101010001",
					FullName:  "Budi Santoso",
					LegalName: "BUDI SANTOSO",
					IsActive:  true,
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(1)).
					Return(mockCustomer, nil).Once()

				mockCustomerRepo.On("Update", mock.Anything, mock.MatchedBy(func(customer *entities.Customer) bool {
					return customer.FullName == "Budi Santoso Updated" &&
						customer.LegalName == "BUDI SANTOSO" // Legal name unchanged
				})).Return(nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:       "Success - Update multiple fields",
			customerID: 2,
			req: services.UpdateCustomerRequest{
				FullName:   "Annisa Updated",
				LegalName:  "ANNISA UPDATED",
				BirthPlace: "Bandung Updated",
				BirthDate:  time.Date(1995, 5, 15, 0, 0, 0, 0, time.UTC),
				Salary:     15000000,
				IsActive:   boolPtr(false),
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository) {
				mockCustomer := &entities.Customer{
					ID:         2,
					NIK:        "3201010101010002",
					FullName:   "Annisa Putri",
					LegalName:  "ANNISA PUTRI",
					BirthPlace: "Bandung",
					BirthDate:  time.Date(1992, 5, 15, 0, 0, 0, 0, time.UTC),
					Salary:     12000000,
					IsActive:   true,
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(2)).
					Return(mockCustomer, nil).Once()

				mockCustomerRepo.On("Update", mock.Anything, mock.MatchedBy(func(customer *entities.Customer) bool {
					return customer.FullName == "Annisa Updated" &&
						customer.LegalName == "ANNISA UPDATED" &&
						customer.BirthPlace == "Bandung Updated" &&
						customer.Salary == 15000000 &&
						!customer.IsActive
				})).Return(nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:       "Failed - Customer not found",
			customerID: 999,
			req: services.UpdateCustomerRequest{
				FullName: "Updated Name",
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository) {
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
			name:       "Failed - Underage update (age < 21)",
			customerID: 3,
			req: services.UpdateCustomerRequest{
				BirthDate: time.Now().AddDate(-20, 0, 0), // 20 years old
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository) {
				mockCustomer := &entities.Customer{
					ID:        3,
					BirthDate: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(3)).
					Return(mockCustomer, nil).Once()
			},
			expectedError: "customer must be at least 21 years old",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "customer must be at least 21 years old")
			},
		},
		{
			name:       "Failed - Database error on update",
			customerID: 1,
			req: services.UpdateCustomerRequest{
				FullName: "Updated Name",
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository) {
				mockCustomer := &entities.Customer{
					ID:  1,
					NIK: "3201010101010001",
				}

				mockCustomerRepo.On("FindByID", mock.Anything, uint(1)).
					Return(mockCustomer, nil).Once()

				mockCustomerRepo.On("Update", mock.Anything, mock.Anything).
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
			mockCustomerRepo := &mocks.CustomerRepository{}
			mockLimitRepo := &mocks.LimitRepository{}

			// Setup mock expectations
			if tc.mockSetup != nil {
				tc.mockSetup(mockCustomerRepo)
			}

			// Create service
			customerService := services.NewCustomerService(mockCustomerRepo, mockLimitRepo)

			// Execute
			ctx := context.Background()
			err := customerService.UpdateCustomer(ctx, tc.customerID, tc.req)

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
		})
	}
}

func TestCustomerServiceUpdateCustomerLimit(t *testing.T) {
	testCases := []struct {
		name           string
		customerID     uint
		req            services.UpdateCustomerLimitRequest
		mockSetup      func(*mocks.CustomerRepository, *mocks.LimitRepository)
		expectedError  string
		expectedResult func(*testing.T, error)
	}{
		{
			name:       "Success - Create new limit",
			customerID: 1,
			req: services.UpdateCustomerLimitRequest{
				Tenor:       1,
				LimitAmount: 1000000,
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				// Customer exists
				mockCustomerRepo.On("FindByID", mock.Anything, uint(1)).
					Return(&entities.Customer{ID: 1}, nil).Once()

				// Limit doesn't exist
				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(1), 1).
					Return((*entities.CustomerLimit)(nil), nil).Once()

				// Create new limit
				mockLimitRepo.On("Create", mock.Anything, mock.MatchedBy(func(limit *entities.CustomerLimit) bool {
					return limit.CustomerID == 1 &&
						limit.Tenor == 1 &&
						limit.LimitAmount == 1000000 &&
						limit.UsedAmount == 0
				})).Return(nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:       "Success - Update existing limit",
			customerID: 2,
			req: services.UpdateCustomerLimitRequest{
				Tenor:       3,
				LimitAmount: 2000000,
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				// Customer exists
				mockCustomerRepo.On("FindByID", mock.Anything, uint(2)).
					Return(&entities.Customer{ID: 2}, nil).Once()

				// Limit exists with used amount
				existingLimit := &entities.CustomerLimit{
					ID:          1,
					CustomerID:  2,
					Tenor:       3,
					LimitAmount: 1500000,
					UsedAmount:  500000,
				}

				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(2), 3).
					Return(existingLimit, nil).Once()

				// Update limit
				mockLimitRepo.On("Update", mock.Anything, mock.MatchedBy(func(limit *entities.CustomerLimit) bool {
					return limit.LimitAmount == 2000000 // Updated amount
				})).Return(nil).Once()
			},
			expectedError: "",
			expectedResult: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:       "Failed - Limit below used amount",
			customerID: 3,
			req: services.UpdateCustomerLimitRequest{
				Tenor:       6,
				LimitAmount: 500000, // Less than used amount
			},
			mockSetup: func(mockCustomerRepo *mocks.CustomerRepository, mockLimitRepo *mocks.LimitRepository) {
				mockCustomerRepo.On("FindByID", mock.Anything, uint(3)).
					Return(&entities.Customer{ID: 3}, nil).Once()

				// Limit exists with high used amount
				existingLimit := &entities.CustomerLimit{
					ID:          2,
					CustomerID:  3,
					Tenor:       6,
					LimitAmount: 1000000,
					UsedAmount:  800000, // Used 800k
				}

				mockLimitRepo.On("FindByCustomerIDAndTenor", mock.Anything, uint(3), 6).
					Return(existingLimit, nil).Once()
			},
			expectedError: "cannot set limit below used amount",
			expectedResult: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "cannot set limit below used amount")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Setup mocks
			mockCustomerRepo := &mocks.CustomerRepository{}
			mockLimitRepo := &mocks.LimitRepository{}

			// Setup mock expectations
			if tc.mockSetup != nil {
				tc.mockSetup(mockCustomerRepo, mockLimitRepo)
			}

			// Create service
			customerService := services.NewCustomerService(mockCustomerRepo, mockLimitRepo)

			// Execute
			ctx := context.Background()
			err := customerService.UpdateCustomerLimit(ctx, tc.customerID, tc.req)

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

// Helper functions
func boolPtr(b bool) *bool {
	return &b
}
