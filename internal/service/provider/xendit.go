package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"payment-gateway-api/internal/config"
	"payment-gateway-api/internal/pkg"

	"github.com/gin-gonic/gin"
)


type xenditProvider struct {
	baseURL string
	apiKey  string
}


func NewXenditProvider(cfg config.Config) Provider {
	return &xenditProvider{baseURL: cfg.XenditBaseURL, apiKey: cfg.XenditAPIKey}
}


func (x *xenditProvider) Name() string { return "xendit" }


func (x *xenditProvider) CreatePayment(req CreatePaymentRequest) (CreatePaymentResult, error) {
	external := pkg.GenerateID("inv_")
	payload := map[string]any{
		"external_id": external,
		"amount": req.Amount,
		"currency": req.Currency,
	}
	b, _ := json.Marshal(payload)
	hreq, _ := http.NewRequest("POST", fmt.Sprintf("%s/v2/invoices", x.baseURL), bytes.NewReader(b))
	hreq.Header.Set("Content-Type", "application/json")
	hreq.SetBasicAuth(x.apiKey, "")
	resp, err := http.DefaultClient.Do(hreq)
	if err != nil {
		return CreatePaymentResult{}, err
	}
	defer resp.Body.Close()
	var o struct {
		ID        string `json:"id"`
		InvoiceURL string `json:"invoice_url"`
		ExternalID string `json:"external_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&o); err != nil {
		return CreatePaymentResult{}, err
	}
	return CreatePaymentResult{ExternalID: o.ExternalID, PaymentURL: o.InvoiceURL}, nil
}


func (x *xenditProvider) HandleWebhook(c *gin.Context) (string, string, error) {
	var body struct{
		ExternalID string `json:"external_id"`
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil { return "", "", err }
	return body.ExternalID, mapXenditStatus(body.Status), nil
}


func mapXenditStatus(s string) string {
	switch s {
		case "PAID": return "paid"
		case "EXPIRED": return "expired"
		case "FAILED": return "failed"
		default: return "pending"
	}
}