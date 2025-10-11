package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"payment-gateway-api/internal/config"
	"payment-gateway-api/internal/pkg"

	"github.com/gin-gonic/gin"
	"github.com/xendit/xendit-go/v7"
	invoice "github.com/xendit/xendit-go/v7/invoice"
)


type xenditProvider struct {
	client *xendit.APIClient
}

func NewXenditProvider(cfg config.Config) Provider {
	client := xendit.NewClient(cfg.XenditAPIKey)
	return &xenditProvider{
		client: client,
	}
}

func (x *xenditProvider) Name() string { return "xendit" }

func (x *xenditProvider) CreatePayment(req CreatePaymentRequest) (CreatePaymentResult, error) {
	externalID := pkg.GenerateID("xndt_")

	createInvoiceReq := invoice.NewCreateInvoiceRequest(externalID, float64(req.Amount))
	if createInvoiceReq == nil {
		return CreatePaymentResult{}, fmt.Errorf("failed to create invoice request")
	}

	successURL := "https://your-frontend.app/success"
	failURL := "https://your-frontend.app/fail"
	createInvoiceReq.SuccessRedirectUrl = &successURL
	createInvoiceReq.FailureRedirectUrl = &failURL

	resp, httpResp, err := x.client.InvoiceApi.
		CreateInvoice(context.Background()).
		CreateInvoiceRequest(*createInvoiceReq).
		Execute()

	if err != nil {
		fmt.Println("❌ Error Xendit Invoice:", err)
		fmt.Println("HTTP response:", httpResp)
		return CreatePaymentResult{}, err
	}

	if resp == nil {
		return CreatePaymentResult{}, fmt.Errorf("❌ Xendit response is nil")
	}

	paymentURL := resp.GetInvoiceUrl()
	if paymentURL == "" {
		return CreatePaymentResult{}, fmt.Errorf("❌ Xendit invoice url is empty")
	}

	fmt.Printf("[DEBUG] Invoice response: %+v\n", resp)

	return CreatePaymentResult{
		ExternalID: externalID,
		PaymentURL: paymentURL,
	}, nil
}



func (x *xenditProvider) HandleWebhook(c *gin.Context) (string, string, string, error) {
	
	// 1) Ambil raw body dari webhook Xendit
    body, err := c.GetRawData()
    if err != nil {
        return "", "", "", err
    }

    // 2) Parse JSON ke struct bawaan SDK
    var callback invoice.InvoiceCallback
    if err := json.Unmarshal(body, &callback); err != nil {
        return "", "", "", err
    }

    externalID := callback.GetExternalId()
    status := callback.GetStatus()
    paymentType := callback.GetPaymentMethod()

    fmt.Printf("[📨 XENDIT WEBHOOK] external_id=%s | status=%s | payment_method=%s\n",
        externalID, status, paymentType)


    return externalID, mapXenditStatus(status), paymentType, nil
}


// func (x *xenditProvider) HandleWebhook(c *gin.Context) (string, string, string, error) {
	
// 	var payload map[string]interface{}
// 	if err := c.ShouldBindJSON(&payload); err != nil {
// 		return "", "", "", err
// 	}

// 	externalIDRaw, ok := payload["external_id"]
// 	if !ok {
// 		return "", "", "", errors.New("missing external_id in webhook payload")
// 	}
// 	externalID, ok := externalIDRaw.(string)
// 	if !ok {
// 		return "", "", "", errors.New("invalid external_id format")
// 	}

// 	statusRaw, ok := payload["status"]
// 	if !ok {
// 		return externalID, "", "", errors.New("missing status in webhook payload")
// 	}
// 	status, ok := statusRaw.(string)
// 	if !ok {
// 		return externalID, "", "", errors.New("invalid status format")
// 	}

// 	methodRaw, ok := payload["external_id"]
// 	var paymentType string
// 	if !ok {
// 		// payment_method kadang bisa kosong (misal unpaid/expired)
// 		paymentType = "abc"
		
// 		return externalID, status, paymentType, nil
// 	}
// 	if methodRaw != nil {
		
// 		paymentType, _ = methodRaw.(string)
// 		return externalID, status, paymentType, nil
// 	}

// 	// logging payload
// 	fmt.Printf("[📨 XENDIT WEBHOOK] external_id=%s, status=%s, method=%s\n",
// 		externalID, status, paymentType)

// 	return externalID, status, paymentType, nil
// }


func mapXenditStatus(s string) string {
	switch s {
		case "PAID": return "paid"
		case "EXPIRED": return "expired"
		case "FAILED": return "failed"
		default: return "pending"
	}
}