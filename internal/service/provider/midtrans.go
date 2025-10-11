package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"payment-gateway-api/internal/config"
	"payment-gateway-api/internal/pkg"

	"github.com/gin-gonic/gin"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)


type midtransProvider struct {
	env midtrans.EnvironmentType
	serverKey string
	core      coreapi.Client
	sn        snap.Client
}


func NewMidtransProvider(cfg *config.Config) Provider {
	env := midtrans.Sandbox

	var coreC coreapi.Client
	coreC.New(cfg.MidtransServerKey, env)

	var snapC snap.Client
	snapC.New(cfg.MidtransServerKey, env)

	return &midtransProvider{
		serverKey: cfg.MidtransServerKey,
		env:       env,
		core:      coreC,
		sn:        snapC,
	}
}


func (m *midtransProvider) Name() string { return "midtrans" }


func (m *midtransProvider) CreatePayment(req CreatePaymentRequest) (CreatePaymentResult, error) {
	midtrans.ServerKey = m.serverKey
	midtrans.Environment = m.env

	s := snap.Client{}
	s.New(m.serverKey, m.env)

	orderID := pkg.GenerateID("order_")

	reqSnap := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(req.Amount),
		},
		CreditCard: &snap.CreditCardDetails{
			Secure: true,
		},
	}

	snapResp, err := s.CreateTransaction(reqSnap)
	if err != nil {
		return CreatePaymentResult{}, err
	}

	return CreatePaymentResult{
		ExternalID: orderID,
		PaymentURL: snapResp.RedirectURL,
	}, nil
}



func (m *midtransProvider) HandleWebhook(c *gin.Context) (string, string, string, error) {
	
	var payload map[string]any
	if err := json.NewDecoder(c.Request.Body).Decode(&payload); err != nil {
		return "", "", "", err
	}

	orderID, ok := payload["order_id"].(string)
	if !ok || orderID == "" {
		return "", "", "", errors.New("missing order_id in webhook payload")
	}

	statusRes, midErr := m.core.CheckTransaction(orderID)
	if midErr != nil {
		return "", "", "", fmt.Errorf("midtrans check error: %s", midErr.GetMessage())
	}

	paymentType := ""
	if paymentType == "" && statusRes.PaymentType != "" {
		paymentType = statusRes.PaymentType
	}

	return orderID, mapMidtransStatus(statusRes.TransactionStatus), paymentType, nil
}


func mapMidtransStatus(status string) string {
	switch status {
	case "settlement":
		return "paid"
	case "pending":
		return "pending"
	default:
		return "failed"
	}
}