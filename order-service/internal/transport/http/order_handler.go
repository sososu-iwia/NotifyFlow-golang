package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	useCase OrderUseCase
}

func NewOrderHandler(useCase OrderUseCase) *OrderHandler {
	return &OrderHandler{useCase: useCase}
}

type CreateOrderRequest struct {
	CustomerID string `json:"customer_id" binding:"required"`
	ItemName   string `json:"item_name"   binding:"required"`
	Amount     int64  `json:"amount"      binding:"required,gt=0"`
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.useCase.CreateOrder(c.Request.Context(), req.CustomerID, req.ItemName, req.Amount)
	if err != nil {
		if err.Error() == "payment service unavailable" || err.Error() == "payment declined" {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payment service unavailable"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	order, err := h.useCase.GetOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

type RevenueResponse struct {
	CustomerID  string `json:"customer_id"`
	TotalAmount int64  `json:"total_amount"`
	OrdersCount int64  `json:"orders_count"`
}

func (h *OrderHandler) GetCustomerRevenue(c *gin.Context) {
	customerID := c.Query("customer_id")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "customer_id is required"})
		return
	}

	totalAmount, ordersCount, err := h.useCase.GetCustomerRevenue(c.Request.Context(), customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, RevenueResponse{
		CustomerID:  customerID,
		TotalAmount: totalAmount,
		OrdersCount: ordersCount,
	})
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	id := c.Param("id")
	err := h.useCase.CancelOrder(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "cannot cancel paid order" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "order cancelled"})
}
