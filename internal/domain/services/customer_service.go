package services

import (
	"context"
	"errors"
	"fmt"
	"kb-finance-test/internal/domain/entities"
	"kb-finance-test/internal/domain/repositories"
	"time"
)

type CustomerService interface {
	CreateCustomer(ctx context.Context, req CreateCustomerRequest) (*entities.Customer, error)
	GetCustomerByID(ctx context.Context, id uint) (*CustomerDetailResponse, error)
	GetCustomers(ctx context.Context, req ListCustomersRequest) (*ListCustomersResponse, error)
	UpdateCustomer(ctx context.Context, id uint, req UpdateCustomerRequest) error
	DeleteCustomer(ctx context.Context, id uint) error
	GetCustomerLimits(ctx context.Context, customerID uint) ([]*CustomerLimitResponse, error)
	UpdateCustomerLimit(ctx context.Context, customerID uint, req UpdateCustomerLimitRequest) error
	ValidateCustomer(ctx context.Context, customerID uint) error
}

type customerService struct {
	customerRepo repositories.CustomerRepository
	limitRepo    repositories.LimitRepository
}

func NewCustomerService(customerRepo repositories.CustomerRepository, limitRepo repositories.LimitRepository) CustomerService {
	return &customerService{
		customerRepo: customerRepo,
		limitRepo:    limitRepo,
	}
}

type CreateCustomerRequest struct {
	NIK            string    `json:"nik" binding:"required"`
	FullName       string    `json:"full_name" binding:"required"`
	LegalName      string    `json:"legal_name" binding:"required"`
	BirthPlace     string    `json:"birth_place" binding:"required"`
	BirthDate      time.Time `json:"birth_date" binding:"required"`
	Salary         float64   `json:"salary" binding:"required,min=0"`
	KTPPhotoURL    string    `json:"ktp_photo_url" binding:"required,url"`
	SelfiePhotoURL string    `json:"selfie_photo_url" binding:"required,url"`
}

func (s *customerService) CreateCustomer(ctx context.Context, req CreateCustomerRequest) (*entities.Customer, error) {
	// Check if NIK already exists
	existingCustomer, _ := s.customerRepo.FindByNIK(ctx, req.NIK)
	if existingCustomer != nil {
		return nil, errors.New("customer with this NIK already exists")
	}

	// Validate age (minimum 21 years)
	age := time.Now().Year() - req.BirthDate.Year()
	if age < 21 {
		return nil, errors.New("customer must be at least 21 years old")
	}

	// Validate salary
	if req.Salary <= 0 {
		return nil, errors.New("salary must be greater than 0")
	}

	// Create customer
	customer := &entities.Customer{
		NIK:            req.NIK,
		FullName:       req.FullName,
		LegalName:      req.LegalName,
		BirthPlace:     req.BirthPlace,
		BirthDate:      req.BirthDate,
		Salary:         req.Salary,
		KTPPhotoURL:    req.KTPPhotoURL,
		SelfiePhotoURL: req.SelfiePhotoURL,
		IsActive:       true,
	}

	if err := s.customerRepo.Create(ctx, customer); err != nil {
		return nil, fmt.Errorf("failed to create customer: %v", err)
	}

	// Create default limits based on salary
	if err := s.createDefaultLimits(ctx, customer.ID, req.Salary); err != nil {
		// Rollback customer creation
		_ = s.customerRepo.Delete(ctx, customer.ID)
		return nil, fmt.Errorf("failed to create default limits: %v", err)
	}

	return customer, nil
}

type CustomerDetailResponse struct {
	ID             uint                    `json:"id"`
	NIK            string                  `json:"nik"`
	FullName       string                  `json:"full_name"`
	LegalName      string                  `json:"legal_name"`
	BirthPlace     string                  `json:"birth_place"`
	BirthDate      time.Time               `json:"birth_date"`
	Salary         float64                 `json:"salary"`
	KTPPhotoURL    string                  `json:"ktp_photo_url"`
	SelfiePhotoURL string                  `json:"selfie_photo_url"`
	IsActive       bool                    `json:"is_active"`
	Limits         []CustomerLimitResponse `json:"limits"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
}

func (s *customerService) GetCustomerByID(ctx context.Context, id uint) (*CustomerDetailResponse, error) {
	customer, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("database error: %v", err)
	}

	if customer == nil {
		return nil, errors.New("customer not found")
	}

	// Get customer limits
	limits, err := s.limitRepo.FindByCustomerID(ctx, customer.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer limits: %v", err)
	}

	// Build limit responses
	var limitResponses []CustomerLimitResponse
	for _, limit := range limits {
		limitResponses = append(limitResponses, CustomerLimitResponse{
			ID:              limit.ID,
			Tenor:           limit.Tenor,
			LimitAmount:     limit.LimitAmount,
			UsedAmount:      limit.UsedAmount,
			RemainingAmount: limit.RemainingAmount,
			CreatedAt:       limit.CreatedAt,
			UpdatedAt:       limit.UpdatedAt,
		})
	}

	return &CustomerDetailResponse{
		ID:             customer.ID,
		NIK:            customer.NIK,
		FullName:       customer.FullName,
		LegalName:      customer.LegalName,
		BirthPlace:     customer.BirthPlace,
		BirthDate:      customer.BirthDate,
		Salary:         customer.Salary,
		KTPPhotoURL:    customer.KTPPhotoURL,
		SelfiePhotoURL: customer.SelfiePhotoURL,
		IsActive:       customer.IsActive,
		Limits:         limitResponses,
		CreatedAt:      customer.CreatedAt,
		UpdatedAt:      customer.UpdatedAt,
	}, nil
}

type ListCustomersRequest struct {
	Limit    int    `form:"limit,default=10" binding:"min=1,max=100"`
	Offset   int    `form:"offset,default=0" binding:"min=0"`
	Search   string `form:"search"`
	IsActive *bool  `form:"is_active"`
}

type ListCustomersResponse struct {
	Customers []CustomerListResponse `json:"customers"`
	Total     int64                  `json:"total"`
	Limit     int                    `json:"limit"`
	Offset    int                    `json:"offset"`
}

type CustomerListResponse struct {
	ID        uint      `json:"id"`
	NIK       string    `json:"nik"`
	FullName  string    `json:"full_name"`
	LegalName string    `json:"legal_name"`
	Salary    float64   `json:"salary"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *customerService) GetCustomers(ctx context.Context, req ListCustomersRequest) (*ListCustomersResponse, error) {
	// Build filters
	filters := make(map[string]interface{})
	if req.Search != "" {
		filters["search"] = req.Search
	}
	if req.IsActive != nil {
		filters["is_active"] = *req.IsActive
	}

	// Get customers
	customers, err := s.customerRepo.List(ctx, req.Limit, req.Offset, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get customers: %v", err)
	}

	// Get total count
	total, err := s.customerRepo.Count(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %v", err)
	}

	// Convert to response
	var customerResponses []CustomerListResponse
	for _, customer := range customers {
		customerResponses = append(customerResponses, CustomerListResponse{
			ID:        customer.ID,
			NIK:       customer.NIK,
			FullName:  customer.FullName,
			LegalName: customer.LegalName,
			Salary:    customer.Salary,
			IsActive:  customer.IsActive,
			CreatedAt: customer.CreatedAt,
		})
	}

	return &ListCustomersResponse{
		Customers: customerResponses,
		Total:     total,
		Limit:     req.Limit,
		Offset:    req.Offset,
	}, nil
}

type UpdateCustomerRequest struct {
	FullName       string    `json:"full_name"`
	LegalName      string    `json:"legal_name"`
	BirthPlace     string    `json:"birth_place"`
	BirthDate      time.Time `json:"birth_date"`
	Salary         float64   `json:"salary" binding:"min=0"`
	KTPPhotoURL    string    `json:"ktp_photo_url" binding:"omitempty,url"`
	SelfiePhotoURL string    `json:"selfie_photo_url" binding:"omitempty,url"`
	IsActive       *bool     `json:"is_active"`
}

func (s *customerService) UpdateCustomer(ctx context.Context, id uint, req UpdateCustomerRequest) error {
	customer, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if customer == nil {
		return errors.New("customer not found")
	}

	// Update fields if provided
	if req.FullName != "" {
		customer.FullName = req.FullName
	}
	if req.LegalName != "" {
		customer.LegalName = req.LegalName
	}
	if req.BirthPlace != "" {
		customer.BirthPlace = req.BirthPlace
	}
	if !req.BirthDate.IsZero() {
		// Validate age
		age := time.Now().Year() - req.BirthDate.Year()
		if age < 21 {
			return errors.New("customer must be at least 21 years old")
		}
		customer.BirthDate = req.BirthDate
	}
	if req.Salary > 0 {
		customer.Salary = req.Salary
	}
	if req.KTPPhotoURL != "" {
		customer.KTPPhotoURL = req.KTPPhotoURL
	}
	if req.SelfiePhotoURL != "" {
		customer.SelfiePhotoURL = req.SelfiePhotoURL
	}
	if req.IsActive != nil {
		customer.IsActive = *req.IsActive
	}

	return s.customerRepo.Update(ctx, customer)
}

func (s *customerService) DeleteCustomer(ctx context.Context, id uint) error {
	// Check if customer exists
	customer, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if customer == nil {
		return errors.New("customer not found")
	}

	// Soft delete by deactivating
	customer.IsActive = false
	return s.customerRepo.Update(ctx, customer)
}

type CustomerLimitResponse struct {
	ID              uint      `json:"id"`
	Tenor           int       `json:"tenor"`
	LimitAmount     float64   `json:"limit_amount"`
	UsedAmount      float64   `json:"used_amount"`
	RemainingAmount float64   `json:"remaining_amount"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (s *customerService) GetCustomerLimits(ctx context.Context, customerID uint) ([]*CustomerLimitResponse, error) {
	// Check if customer exists
	if _, err := s.customerRepo.FindByID(ctx, customerID); err != nil {
		return nil, fmt.Errorf("database error: %v", err)
	}

	// Get limits
	limits, err := s.limitRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer limits: %v", err)
	}

	// Convert to response
	var responses []*CustomerLimitResponse
	for _, limit := range limits {
		responses = append(responses, &CustomerLimitResponse{
			ID:              limit.ID,
			Tenor:           limit.Tenor,
			LimitAmount:     limit.LimitAmount,
			UsedAmount:      limit.UsedAmount,
			RemainingAmount: limit.RemainingAmount,
			CreatedAt:       limit.CreatedAt,
			UpdatedAt:       limit.UpdatedAt,
		})
	}

	return responses, nil
}

type UpdateCustomerLimitRequest struct {
	Tenor       int     `json:"tenor" binding:"required,oneof=1 2 3 6"`
	LimitAmount float64 `json:"limit_amount" binding:"required,min=0"`
}

func (s *customerService) UpdateCustomerLimit(ctx context.Context, customerID uint, req UpdateCustomerLimitRequest) error {
	// Check if customer exists
	if _, err := s.customerRepo.FindByID(ctx, customerID); err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	// Find existing limit
	limit, err := s.limitRepo.FindByCustomerIDAndTenor(ctx, customerID, req.Tenor)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if limit == nil {
		// Create new limit
		limit = &entities.CustomerLimit{
			CustomerID:  customerID,
			Tenor:       req.Tenor,
			LimitAmount: req.LimitAmount,
			UsedAmount:  0,
		}
		return s.limitRepo.Create(ctx, limit)
	}

	// Cannot reduce limit below used amount
	if req.LimitAmount < limit.UsedAmount {
		return fmt.Errorf("cannot set limit below used amount. Current used: %.2f", limit.UsedAmount)
	}

	limit.LimitAmount = req.LimitAmount
	return s.limitRepo.Update(ctx, limit)
}

func (s *customerService) ValidateCustomer(ctx context.Context, customerID uint) error {
	customer, err := s.customerRepo.FindByID(ctx, customerID)
	if err != nil {
		return fmt.Errorf("database error: %v", err)
	}

	if customer == nil {
		return errors.New("customer not found")
	}

	if !customer.IsActive {
		return errors.New("customer is inactive")
	}

	// Additional validation logic can be added here
	// e.g., check for fraud, credit score, etc.

	return nil
}

// Helper function to create default limits based on salary
func (s *customerService) createDefaultLimits(ctx context.Context, customerID uint, salary float64) error {
	// Calculate limits based on salary (example formula)
	// In real application, this would be more complex
	limits := []struct {
		tenor   int
		percent float64
	}{
		{1, 0.1}, // 10% of salary for 1 month
		{2, 0.2}, // 20% of salary for 2 months
		{3, 0.5}, // 50% of salary for 3 months
		{6, 0.7}, // 70% of salary for 6 months
	}

	for _, l := range limits {
		limit := &entities.CustomerLimit{
			CustomerID:  customerID,
			Tenor:       l.tenor,
			LimitAmount: salary * l.percent,
			UsedAmount:  0,
		}
		if err := s.limitRepo.Create(ctx, limit); err != nil {
			return err
		}
	}

	return nil
}
