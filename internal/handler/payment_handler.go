package handler

import (
	"net/http"
	"payment-gateway-api/internal/service"

	"github.com/gin-gonic/gin"
)


type PaymentHandler struct { 
	svc service.PaymentService 
}


func NewPaymentHandler(s service.PaymentService) *PaymentHandler { 
	return &PaymentHandler{svc: s} 
}


type createReq struct {
	Amount int64 `json:"amount" binding:"required,gte=1" example:"150000"`
	Currency string `json:"currency" binding:"required" example:"IDR"`
	Method string `json:"method" binding:"required" example:"qris"`
	Provider string `json:"provider" binding:"required" example:"midtrans"` // midtrans | xendit
}


// Create Payment
// @Summary Create new payment transaction
// @Description Initiate a payment using chosen provider (sandbox, midtrans, xendit)
// @Tags Payments
// @Accept json
// @Produce json
// @Param payload body createReq true "Payment Request Example"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Router /payments/create [post]
func (h *PaymentHandler) Create(c *gin.Context) {
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
	}
	trx, err := h.svc.Create(req.Amount, req.Currency, req.Method, req.Provider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
	}
	c.JSON(http.StatusOK, trx)
}


// Get Status
// @Summary Get payment status by ID
// @Tags Payments
// @Param id path string true "Transaction ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]string
// @Router /payments/status/{id} [get]
func (h *PaymentHandler) GetStatus(c *gin.Context) {
	id := c.Param("id")
	trx, err := h.svc.Get(id)
	if err != nil { 
		c.JSON(http.StatusNotFound, gin.H{
		"error": "not found",
		}); 
	return 
	}
	c.JSON(http.StatusOK, trx)
}