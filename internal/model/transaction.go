package model

import "time"


type TransactionStatus string


const (
	StatusPending TransactionStatus = "pending"
	StatusPaid TransactionStatus = "paid"
	StatusFailed TransactionStatus = "failed"
	StatusExpired TransactionStatus = "expired"
)


type Transaction struct {
	ID string `gorm:"primaryKey;size:64" json:"id"`
	Amount int64 `json:"amount"`
	Currency string `json:"currency"`
	Provider string `json:"provider"`
	Method string `json:"method"`
	Status TransactionStatus `json:"status"`
	ExternalID string `gorm:"index;size:64" json:"external_id"`
	PaymentURL string `json:"payment_url"`
	RawPayload string `json:"raw_payload"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}