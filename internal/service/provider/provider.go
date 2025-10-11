package provider

import "github.com/gin-gonic/gin"


type CreatePaymentRequest struct {
	Amount int64 `json:"amount"`
	Currency string `json:"currency"`
	Method string `json:"method"`
}


type CreatePaymentResult struct {
	ExternalID string
	PaymentURL string
}


type Provider interface {
	Name() string
	CreatePayment(req CreatePaymentRequest) (CreatePaymentResult, error)
	HandleWebhook(c *gin.Context) (externalID string, newStatus string, paymentType string, err error)
}


type Registry struct{ m map[string]Provider }


func NewRegistry() *Registry { return &Registry{m: map[string]Provider{}} }
func (r *Registry) Register(name string, p Provider) { r.m[name] = p }
func (r *Registry) Get(name string) (Provider, bool) { p, ok := r.m[name]; return p, ok }