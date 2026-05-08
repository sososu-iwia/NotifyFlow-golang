package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	useCase PaymentUseCase
}

func NewPaymentHandler(useCase PaymentUseCase) *PaymentHandler {
	return &PaymentHandler{useCase: useCase}
}

type AuthorizeRequest struct {
	OrderID       string `json:"order_id"       binding:"required"`
	Amount        int64  `json:"amount"         binding:"required,gt=0"`
	CustomerEmail string `json:"customer_email" binding:"required"`
}

type AuthorizeResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
}

func (h *PaymentHandler) Authorize(c *gin.Context) {
	var req AuthorizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := h.useCase.ProcessPayment(c.Request.Context(), req.OrderID, req.Amount, req.CustomerEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, AuthorizeResponse{
		TransactionID: payment.TransactionID,
		Status:        string(payment.Status),
	})
}

func (h *PaymentHandler) GetPayment(c *gin.Context) {
	orderID := c.Param("order_id")
	payment, err := h.useCase.GetPaymentByOrderID(c.Request.Context(), orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, payment)
}
