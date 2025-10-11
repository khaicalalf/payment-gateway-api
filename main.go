package main

import (
	"log"
	"os"
	"payment-gateway-api/internal/config"
	"payment-gateway-api/internal/repository"
	"payment-gateway-api/internal/routes"
	"payment-gateway-api/internal/service"
	"payment-gateway-api/internal/service/provider"

	_ "payment-gateway-api/internal/docs" // swagger docs (generated)

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Payment Gateway Aggregator API
// @version 1.0
// @description Modular payment API integrating multiple providers (Sandbox/Midtrans/Xendit)
// @BasePath /api


func main() {
	cfg := config.Load()
	
	
	db, err := repository.NewDB(cfg)
	if err != nil {
	log.Fatalf("failed to init DB: %v", err)
	}
	
	
	reg := provider.NewRegistry()
	reg.Register("midtrans", provider.NewMidtransProvider(&cfg))
	reg.Register("xendit", provider.NewXenditProvider(cfg))
	
	
	repo := repository.NewTransactionRepo(db)
	svc := service.NewPaymentService(cfg, reg, repo)
	
	
	r := routes.SetupRouter(cfg, svc)
	
	
	// Swagger route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run("0.0.0.0:" + port)
	
	log.Printf("Server running at %s", cfg.HTTPAddr())
	if err := r.Run(cfg.HTTPAddr()); err != nil {
	log.Fatal(err)
	}
}