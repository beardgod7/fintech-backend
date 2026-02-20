package transaction

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

// Deposit godoc
// @Summary      Deposit funds
// @Description  Deposit money into an account
// @Tags         transaction
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body DepositRequest true "Deposit details"
// @Success      200 {object} TransactionResponse
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Router       /transaction/deposit [post]
func (h *Handler) Deposit(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var req DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	res, err := h.service.Deposit(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Withdraw godoc
// @Summary      Withdraw funds
// @Description  Withdraw money from an account
// @Tags         transaction
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body WithdrawRequest true "Withdrawal details"
// @Success      200 {object} TransactionResponse
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Router       /transaction/withdraw [post]
func (h *Handler) Withdraw(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	res, err := h.service.Withdraw(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Transfer godoc
// @Summary      Transfer funds
// @Description  Transfer money to another account
// @Tags         transaction
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body TransferRequest true "Transfer details"
// @Success      200 {object} TransactionResponse
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Router       /transaction/transfer [post]
func (h *Handler) Transfer(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	res, err := h.service.Transfer(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetTransactionHistory godoc
// @Summary      Get transaction history
// @Description  Get transaction history for user or specific account
// @Tags         transaction
// @Security     BearerAuth
// @Produce      json
// @Param        account_id query string false "Account ID (optional)"
// @Param        page query int false "Page number" default(1)
// @Param        page_size query int false "Page size" default(20)
// @Success      200 {object} TransactionHistoryResponse
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Router       /transaction/history [get]
func (h *Handler) GetTransactionHistory(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var accountID *uuid.UUID
	if accountIDStr := c.Query("account_id"); accountIDStr != "" {
		id, err := uuid.Parse(accountIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account_id"})
			return
		}
		accountID = &id
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	res, err := h.service.GetTransactionHistory(userID.(uuid.UUID), accountID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}
