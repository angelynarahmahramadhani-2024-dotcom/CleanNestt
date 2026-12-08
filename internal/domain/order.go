package domain

import (
	"context"
	"time"
)

type OrderStatus string

const (
	StatusDiterima    OrderStatus = "diterima"
	StatusDiproses    OrderStatus = "diproses"
	StatusSiapDiambil OrderStatus = "siap_diambil"
	StatusSelesai     OrderStatus = "selesai"
	StatusDibatalkan  OrderStatus = "dibatalkan"
)

type PaymentStatus string

const (
	PaymentBelum    PaymentStatus = "belum"
	PaymentSebagian PaymentStatus = "sebagian"
	PaymentLunas    PaymentStatus = "lunas"
)

type Order struct {
	ID              int64            `json:"id"`
	OrderCode       string           `json:"order_code"`
	CustomerID      int64            `json:"customer_id"`
	CustomerName    string           `json:"customer_name,omitempty"`
	CashierID       int64            `json:"cashier_id"`
	CashierName     string           `json:"cashier_name,omitempty"`
	Status          OrderStatus      `json:"status"`
	TotalPrice      float64          `json:"total_price"`
	PaidAmount      float64          `json:"paid_amount"`
	PaymentStatus   PaymentStatus    `json:"payment_status"`
	Notes           string           `json:"notes"`
	EstimatedDoneAt time.Time        `json:"estimated_done_at"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	Items           []OrderItem      `json:"items,omitempty"`
	Logs            []OrderStatusLog `json:"logs,omitempty"`
}

type OrderItem struct {
	ID           int64       `json:"id"`
	OrderID      int64       `json:"order_id"`
	ServiceID    int64       `json:"service_id"`
	ServiceName  string      `json:"service_name,omitempty"`
	Quantity     float64     `json:"quantity"`
	Unit         ServiceUnit `json:"unit"`
	PricePerUnit float64     `json:"price_per_unit"`
	Subtotal     float64     `json:"subtotal"`
}

type OrderStatusLog struct {
	ID            int64       `json:"id"`
	OrderID       int64       `json:"order_id"`
	OldStatus     OrderStatus `json:"old_status"`
	NewStatus     OrderStatus `json:"new_status"`
	ChangedBy     int64       `json:"changed_by"`
	ChangedByName string      `json:"changed_by_name,omitempty"`
	Note          string      `json:"note"`
	ChangedAt     time.Time   `json:"changed_at"`
}

type OrderFilter struct {
	Status     *OrderStatus
	CustomerID *int64
	StartDate  *time.Time
	EndDate    *time.Time
	Limit      int
	Offset     int
}

type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	GetByID(ctx context.Context, id int64) (*Order, error)
	GetByCode(ctx context.Context, orderCode string) (*Order, error)
	List(ctx context.Context, filter OrderFilter) ([]Order, error)
	UpdateStatus(ctx context.Context, id int64, newStatus OrderStatus) error
	UpdatePayment(ctx context.Context, id int64, paidAmount float64, paymentStatus PaymentStatus) error
	CreateStatusLog(ctx context.Context, log *OrderStatusLog) error
	GetStatusLogs(ctx context.Context, orderID int64) ([]OrderStatusLog, error)
}
