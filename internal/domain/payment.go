package domain

import (
	"context"
	"time"
)

type PaymentMethod string

const (
	MethodCash     PaymentMethod = "tunai"
	MethodTransfer PaymentMethod = "transfer"
	MethodQRIS     PaymentMethod = "qris"
)

type Payment struct {
	ID             int64         `json:"id"`
	OrderID        int64         `json:"order_id"`
	Amount         float64       `json:"amount"`
	Method         PaymentMethod `json:"method"`
	PaidAt         time.Time     `json:"paid_at"`
	ReceivedBy     int64         `json:"received_by"`
	ReceivedByName string        `json:"received_by_name,omitempty"`
}

type RevenueSummary struct {
	TotalRevenue float64                   `json:"total_revenue"`
	TotalOrders  int64                     `json:"total_orders"`
	ByMethod     map[PaymentMethod]float64 `json:"by_method"`
	StartDate    time.Time                 `json:"start_date"`
	EndDate      time.Time                 `json:"end_date"`
}

type PaymentRepository interface {
	Create(ctx context.Context, payment *Payment) error
	GetByID(ctx context.Context, id int64) (*Payment, error)
	ListByOrderID(ctx context.Context, orderID int64) ([]Payment, error)
	GetRevenueReport(ctx context.Context, start, end time.Time) (*RevenueSummary, error)
}
