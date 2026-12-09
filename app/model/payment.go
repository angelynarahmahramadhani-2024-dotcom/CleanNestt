package model

import "time"

const (
	MethodCash     = "tunai"
	MethodTransfer = "transfer"
	MethodQRIS     = "qris"
)

type Payment struct {
	ID             int64     `json:"id"`
	OrderID        int64     `json:"order_id"`
	Amount         float64   `json:"amount"`
	Method         string    `json:"method"`
	PaidAt         time.Time `json:"paid_at"`
	ReceivedBy     int64     `json:"received_by"`
	ReceivedByName string    `json:"received_by_name,omitempty"`
}

type RecordPaymentRequest struct {
	OrderID int64   `json:"order_id" validate:"required,gt=0"`
	Amount  float64 `json:"amount" validate:"required,gt=0"`
	Method  string  `json:"method" validate:"required,oneof=tunai transfer qris"`
}

type RevenueSummary struct {
	TotalRevenue float64            `json:"total_revenue"`
	TotalOrders  int64              `json:"total_orders"`
	ByMethod     map[string]float64 `json:"by_method"`
	StartDate    time.Time          `json:"start_date"`
	EndDate      time.Time          `json:"end_date"`
}
