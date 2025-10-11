package handler

import (
	"net/http"
	"payment-gateway-api/internal/service"

	"github.com/gin-gonic/gin"
)


type WebhookHandler struct { svc service.PaymentService }


func NewWebhookHandler(s service.PaymentService) *WebhookHandler { return &WebhookHandler{svc: s} }


// Webhook callback per provider
// @Summary Provider webhook
// @Tags Webhooks
// @Param provider path string true "Provider name (sandbox|midtrans|xendit)"
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /webhook/{provider} [post]
func (h *WebhookHandler) Handle(c *gin.Context) {
	providerName := c.Param("provider")
	reg := h.svc.Registry()
	p, ok := reg.Get(providerName)
	if !ok { c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"}); return }
	
	
	extID, status, paymentType, err := p.HandleWebhook(c)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	var raw any
	_ = c.ShouldBindJSON(&raw)
	trx, err := h.svc.UpdateFromWebhook(providerName, extID, status, paymentType, raw)
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"ok": true, "transaction": trx})
}