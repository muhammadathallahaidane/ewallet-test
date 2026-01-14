package handler

import (
	"ewallet-test/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	usecase usecase.WalletUsecaseIntf
}

func NewWalletHandler(r *gin.Engine, uc usecase.WalletUsecaseIntf) {
	handler := &WalletHandler{usecase: uc}
	
    api := r.Group("/api")
    {
        api.GET("/balance/:user_id", handler.GetBalance)
        api.POST("/withdraw", handler.Withdraw)
    }
}

func (h *WalletHandler) GetBalance(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	balance, err := h.usecase.GetBalance(c.Request.Context(), userID)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id": userID,
		"balance": balance,
	})
}

type WithdrawRequest struct {
	UserID string  `json:"user_id" binding:"required"`
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

func (h *WalletHandler) Withdraw(c *gin.Context) {
	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newBalance, err := h.usecase.Withdraw(c.Request.Context(), req.UserID, req.Amount)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "insufficient balance" {
			statusCode = http.StatusBadRequest
		} else if err.Error() == "user not found" {
			statusCode = http.StatusNotFound
		}
		
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"remaining_balance": newBalance,
	})
}