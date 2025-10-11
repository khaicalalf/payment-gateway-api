package service

import (
	"encoding/json"
	"fmt"
	"payment-gateway-api/internal/config"
	"payment-gateway-api/internal/model"
	"payment-gateway-api/internal/repository"
	"payment-gateway-api/internal/service/provider"
)


type PaymentService interface {
	Create(amount int64, currency, method, providerName string) (*model.Transaction, error)
	UpdateFromWebhook(providerName string, externalID, newStatus string, PaymentType string, raw any) (*model.Transaction, error)
	Get(id string) (*model.Transaction, error)
	Registry() *provider.Registry
}


type paymentService struct {
	cfg config.Config
	reg *provider.Registry
	repo repository.TransactionRepo
}


func NewPaymentService(cfg config.Config, reg *provider.Registry, repo repository.TransactionRepo) PaymentService {
	return &paymentService{cfg: cfg, reg: reg, repo: repo}
}


func (s *paymentService) Create(amount int64, currency, method, providerName string) (*model.Transaction, error) {
	p, ok := s.reg.Get(providerName)
	if !ok { return nil, fmt.Errorf("provider %s not found", providerName) }
	res, err := p.CreatePayment(provider.CreatePaymentRequest{Amount: amount, Currency: currency, Method: method})
	if err != nil { return nil, err }
	trx := &model.Transaction{
		ID: res.ExternalID,
		Amount: amount,
		Currency: currency,
		Provider: providerName,
		Method: method,
		Status: model.StatusPending,
		ExternalID: res.ExternalID,
		PaymentURL: res.PaymentURL,
	}
	if err := s.repo.Create(trx); err != nil { return nil, err }
	return trx, nil
}


func (s *paymentService) UpdateFromWebhook(providerName string, externalID, newStatus string, PaymentType string, raw any) (*model.Transaction, error) {
	trx, err := s.repo.FindByExternalID(externalID)
	if err != nil { return nil, err }
	switch newStatus {
	case "paid":
		trx.Status = model.StatusPaid
	case "failed":
		trx.Status = model.StatusFailed
	case "expired":
		trx.Status = model.StatusExpired
	default:
		trx.Status = model.StatusPending
	}
	trx.Method = PaymentType
	b, _ := json.Marshal(raw)
	trx.RawPayload = string(b)
	if err := s.repo.Update(trx); err != nil { return nil, err }
	return trx, nil
}


func (s *paymentService) Get(id string) (*model.Transaction, error) {
	return s.repo.FindByID(id)
}


func (s *paymentService) Registry() *provider.Registry { return s.reg }