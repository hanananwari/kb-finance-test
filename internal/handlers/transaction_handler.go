package handlers

import (
	"kb-finance-test/internal/domain/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactionService services.TransactionService
}

func NewTransactionHandler(transactionService services.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
	}
}

// CreateTransaction godoc
// @Summary Create a new transaction
// @Description Create a new transaction with concurrent transaction handling
// @Tags transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body services.CreateTransactionRequest true "Create transaction request"
// @Success 201 {object} entities.Transaction
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req services.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_error",
			"message": err.Error(),
		})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "User not authenticated",
		})
		return
	}

	transaction, err := h.transactionService.CreateTransaction(c.Request.Context(), req, userID.(uint))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "transaction_failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, transaction)
}

// GetTransaction godoc
// @Summary Get transaction by ID
// @Description Get transaction details
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param id path int true "Transaction ID"
// @Success 200 {object} entities.Transaction
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /transactions/{id} [get]
func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_id",
			"message": "Invalid transaction ID",
		})
		return
	}

	transaction, err := h.transactionService.GetTransactionByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "transaction_not_found",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

// GetTransactions godoc
// @Summary List transactions with pagination
// @Description Get list of transactions with pagination and filtering
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit" default(10) minimum(1) maximum(100)
// @Param offset query int false "Offset" default(0) minimum(0)
// @Param status query string false "Filter by status"
// @Param customer_id query int false "Filter by customer ID"
// @Param transaction_type query string false "Filter by transaction type"
// @Success 200 {object} services.ListTransactionsResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /transactions [get]
func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	var req services.ListTransactionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_error",
			"message": err.Error(),
		})
		return
	}

	// Validate limit
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	response, err := h.transactionService.GetTransactions(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "fetch_failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// ApproveTransaction godoc
// @Summary Approve a transaction
// @Description Approve a pending transaction
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param id path int true "Transaction ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /transactions/{id}/approve [put]
func (h *TransactionHandler) ApproveTransaction(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_id",
			"message": "Invalid transaction ID",
		})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "User not authenticated",
		})
		return
	}

	if err := h.transactionService.ApproveTransaction(c.Request.Context(), uint(id), userID.(uint)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "approval_failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Transaction approved successfully",
	})
}

// RejectTransaction godoc
// @Summary Reject a transaction
// @Description Reject a pending transaction
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param id path int true "Transaction ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /transactions/{id}/reject [put]
func (h *TransactionHandler) RejectTransaction(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_id",
			"message": "Invalid transaction ID",
		})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "User not authenticated",
		})
		return
	}

	if err := h.transactionService.RejectTransaction(c.Request.Context(), uint(id), userID.(uint)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "rejection_failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Transaction rejected successfully",
	})
}

// GetCustomerTransactions godoc
// @Summary Get customer transactions
// @Description Get all transactions for a specific customer
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param customer_id path int true "Customer ID"
// @Param limit query int false "Limit" default(10) minimum(1) maximum(100)
// @Param offset query int false "Offset" default(0) minimum(0)
// @Success 200 {array} entities.Transaction
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /transactions/customer/{customer_id} [get]
func (h *TransactionHandler) GetCustomerTransactions(c *gin.Context) {
	customerID, err := strconv.ParseUint(c.Param("customer_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_id",
			"message": "Invalid customer ID",
		})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	// Validate limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	transactions, err := h.transactionService.GetCustomerTransactions(
		c.Request.Context(),
		uint(customerID),
		limit,
		offset,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "fetch_failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, transactions)
}

// BatchCreateTransactions godoc
// @Summary Batch create transactions
// @Description Create multiple transactions concurrently with worker pool
// @Tags transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body []services.CreateTransactionRequest true "Batch create transactions request"
// @Success 201 {object} services.BatchTransactionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /transactions/batch [post]
func (h *TransactionHandler) BatchCreateTransactions(c *gin.Context) {
	var req []services.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_error",
			"message": err.Error(),
		})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "unauthorized",
			"message": "User not authenticated",
		})
		return
	}

	// Limit batch size for performance and security
	if len(req) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "batch_too_large",
			"message": "Maximum batch size is 100 transactions",
		})
		return
	}

	response, err := h.transactionService.BatchCreateTransactions(
		c.Request.Context(),
		req,
		userID.(uint),
		5, // 5 workers
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "batch_failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}
