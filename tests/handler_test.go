package tests

import (
	"bytes"
	"encoding/json"
	"kb-finance-test/internal/domain/entities"
	"kb-finance-test/internal/domain/services"
	"kb-finance-test/internal/handlers"
	"kb-finance-test/internal/mocks"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	return router
}

func TestAuthHandlerRegister(t *testing.T) {
	// Setup
	router := setupRouter()

	// Create mocks
	mockAuthService := &mocks.AuthService{}

	// Create handler
	authHandler := handlers.NewAuthHandler(mockAuthService)

	// Register route
	router.POST("/register", authHandler.Register)

	// Test data
	reqBody := services.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "Password123!",
		Role:     "staff",
	}

	jsonData, _ := json.Marshal(reqBody)

	// Mock service response
	mockUser := &entities.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
		Role:     entities.UserRoleStaff,
		IsActive: true,
	}

	mockAuthService.On("Register", mock.Anything, reqBody).Return(mockUser, nil)

	// Create request
	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	// Record response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "User registered successfully", response["message"])
	userData := response["user"].(map[string]interface{})
	assert.Equal(t, float64(1), userData["id"])
	assert.Equal(t, "testuser", userData["username"])
	assert.Equal(t, "test@example.com", userData["email"])
	assert.Equal(t, "staff", userData["role"])

	// Verify mock calls
	mockAuthService.AssertExpectations(t)
}

func TestAuthHandlerLogin(t *testing.T) {
	// Setup
	router := setupRouter()

	// Create mocks
	mockAuthService := &mocks.AuthService{}

	// Create handler
	authHandler := handlers.NewAuthHandler(mockAuthService)

	// Register route
	router.POST("/login", authHandler.Login)

	// Test data
	reqBody := services.LoginRequest{
		Username: "testuser",
		Password: "Password123!",
	}

	jsonData, _ := json.Marshal(reqBody)

	// Mock service response
	lastLogin := time.Now()
	profile := &services.ProfileResponse{
		ID:        1,
		Username:  "testuser",
		Email:     "test@example.com",
		Role:      "staff",
		IsActive:  true,
		LastLogin: &lastLogin,
		CreatedAt: time.Now().Add(-24 * time.Hour),
		UpdatedAt: time.Now().Add(-1 * time.Hour),
	}

	loginResponse := &services.LoginResponse{
		AccessToken:  "access_token_123",
		RefreshToken: "refresh_token_123",
		User:         profile,
	}

	mockAuthService.On("Login", mock.Anything, reqBody).Return(loginResponse, nil)

	// Create request
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	// Record response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "access_token_123", response["access_token"])
	assert.Equal(t, "refresh_token_123", response["refresh_token"])
	userData := response["user"].(map[string]interface{})
	assert.Equal(t, float64(1), userData["id"])
	assert.Equal(t, "testuser", userData["username"])

	// Verify mock calls
	mockAuthService.AssertExpectations(t)
}

func TestCustomerHandlerGetCustomer(t *testing.T) {
	// Setup
	router := setupRouter()

	// Create mocks
	mockCustomerService := &mocks.CustomerService{}

	// Create handler
	customerHandler := handlers.NewCustomerHandler(mockCustomerService)

	// Setup middleware untuk auth (simulasi)
	router.Use(func(c *gin.Context) {
		c.Set("user_id", uint(1))
		c.Set("user_role", "staff")
		c.Next()
	})

	// Register route
	router.GET("/customers/:id", customerHandler.GetCustomer)

	// Test data
	customerID := uint(100)

	// Mock service response
	limits := []services.CustomerLimitResponse{
		{
			ID:              1,
			Tenor:           1,
			LimitAmount:     100000,
			UsedAmount:      0,
			RemainingAmount: 100000,
			CreatedAt:       time.Now().Add(-24 * time.Hour),
			UpdatedAt:       time.Now().Add(-1 * time.Hour),
		},
		{
			ID:              2,
			Tenor:           3,
			LimitAmount:     500000,
			UsedAmount:      100000,
			RemainingAmount: 400000,
			CreatedAt:       time.Now().Add(-24 * time.Hour),
			UpdatedAt:       time.Now().Add(-1 * time.Hour),
		},
	}

	customerDetail := &services.CustomerDetailResponse{
		ID:             customerID,
		NIK:            "3201010101010001",
		FullName:       "Budi Santoso",
		LegalName:      "BUDI SANTOSO",
		BirthPlace:     "Jakarta",
		BirthDate:      time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		Salary:         10000000,
		KTPPhotoURL:    "https://storage.xyzfinance.com/ktp/budi.jpg",
		SelfiePhotoURL: "https://storage.xyzfinance.com/selfie/budi.jpg",
		IsActive:       true,
		Limits:         limits,
		CreatedAt:      time.Now().Add(-7 * 24 * time.Hour),
		UpdatedAt:      time.Now().Add(-1 * time.Hour),
	}

	mockCustomerService.On("GetCustomerByID", mock.Anything, customerID).Return(customerDetail, nil)

	// Create request
	req, _ := http.NewRequest("GET", "/customers/100", nil)

	// Record response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, float64(customerID), response["id"])
	assert.Equal(t, "3201010101010001", response["nik"])
	assert.Equal(t, "Budi Santoso", response["full_name"])
	assert.Equal(t, "BUDI SANTOSO", response["legal_name"])
	assert.True(t, response["is_active"].(bool))

	// Verify limits
	limitsData := response["limits"].([]interface{})
	assert.Equal(t, 2, len(limitsData))

	// Verify mock calls
	mockCustomerService.AssertExpectations(t)
}

func TestTransactionHandlerCreateTransaction(t *testing.T) {
	// Setup
	router := setupRouter()

	// Create mocks
	mockTransactionService := &mocks.TransactionService{}

	// Create handler
	transactionHandler := handlers.NewTransactionHandler(mockTransactionService)

	// Setup middleware untuk auth (simulasi)
	router.Use(func(c *gin.Context) {
		c.Set("user_id", uint(1))
		c.Set("user_role", "staff")
		c.Next()
	})

	// Register route
	router.POST("/transactions", transactionHandler.CreateTransaction)

	// Test data
	reqBody := services.CreateTransactionRequest{
		CustomerID:        100,
		Tenor:             3,
		OTR:               300000,
		AdminFee:          50000,
		InstallmentAmount: 116666.67,
		InterestAmount:    10000,
		AssetName:         "TV LED 55 inch",
		TransactionType:   entities.TransactionTypeEcommerce,
	}

	jsonData, _ := json.Marshal(reqBody)

	// Mock service response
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
		Status:            entities.TransactionStatusPending,
		CreatedBy:         uintPtr(1),
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	mockTransactionService.On("CreateTransaction", mock.Anything, reqBody, uint(1)).Return(mockTransaction, nil)

	// Create request
	req, _ := http.NewRequest("POST", "/transactions", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	// Record response
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, float64(1), response["id"])
	assert.Equal(t, "CNTR-20240115-000001", response["contract_number"])
	assert.Equal(t, "TV LED 55 inch", response["asset_name"])
	assert.Equal(t, "pending", response["status"])

	// Verify mock calls
	mockTransactionService.AssertExpectations(t)
}

// Helper function
func uintPtr(i uint) *uint {
	return &i
}
