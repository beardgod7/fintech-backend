package account

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

// CreateAccount godoc
// @Summary      Create new account
// @Description  Create a new bank account (requires completed profile with documents)
// @Tags         account
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body CreateAccountRequest true "Account creation data"
// @Success      201 {object} AccountResponse
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Router       /account [post]
func (h *Handler) CreateAccount(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	res, err := h.service.CreateAccount(userID.(uuid.UUID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, res)
}

// GetUserAccounts godoc
// @Summary      Get user accounts
// @Description  Get all accounts belonging to a user
// @Tags         account
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} AccountListResponse
// @Failure      401 {object} map[string]string
// @Router       /account [get]
func (h *Handler) GetUserAccounts(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	res, err := h.service.GetUserAccounts(userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}
