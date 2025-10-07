package routes

import (
	"payment-gateway-api/internal/config"
	"payment-gateway-api/internal/handler"
	"payment-gateway-api/internal/service"

	"github.com/gin-gonic/gin"
)


func SetupRouter(cfg config.Config, svc service.PaymentService) *gin.Engine {
	r := gin.Default()
	
	
	p := handler.NewPaymentHandler(svc)
	api := r.Group("/api")
	{
		pay := api.Group("/payments")
		{
			pay.POST("/create", p.Create)
			pay.GET("/status/:id", p.GetStatus)
		}
	}
	
	
	wh := handler.NewWebhookHandler(svc)
	r.POST("/webhook/:provider", wh.Handle)
	
	
	return r
}