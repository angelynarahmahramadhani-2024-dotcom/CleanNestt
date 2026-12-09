package model

import "time"

const (
	StatusDiterima    = "diterima"
	StatusDiproses    = "diproses"
	StatusSiapDiambil = "siap_diambil"
	StatusSelesai     = "selesai"
	StatusDibatalkan  = "dibatalkan"

	PaymentBelum    = "belum"
	PaymentSebagian = "sebagian"
	PaymentLunas    = "lunas"
)

type Order struct {
	ID              int64            `json:"id"`
	OrderCode       string           `json:"order_code"`
	CustomerID      int64            `json:"customer_id"`
	CustomerName    string           `json:"customer_name,omitempty"`
	CashierID       int64            `json:"cashier_id"`
	CashierName     string           `json:"cashier_name,omitempty"`
	Status          string           `json:"status"`
	TotalPrice      float64          `json:"total_price"`
	PaidAmount      float64          `json:"paid_amount"`
	PaymentStatus   string           `json:"payment_status"`
	Notes           string           `json:"notes"`
	EstimatedDoneAt time.Time        `json:"estimated_done_at"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	Items           []OrderItem      `json:"items,omitempty"`
	Logs            []OrderStatusLog `json:"logs,omitempty"`
}

type OrderItem struct {
	ID           int64   `json:"id"`
	OrderID      int64   `json:"order_id"`
	ServiceID    int64   `json:"service_id"`
	ServiceName  string  `json:"service_name,omitempty"`
	Quantity     float64 `json:"quantity"`
	Unit         string  `json:"unit"`
	PricePerUnit float64 `json:"price_per_unit"`
	Subtotal     float64 `json:"subtotal"`
}

type OrderStatusLog struct {
	ID            int64     `json:"id"`
	OrderID       int64     `json:"order_id"`
	OldStatus     string    `json:"old_status"`
	NewStatus     string    `json:"new_status"`
	ChangedBy     int64     `json:"changed_by"`
	ChangedByName string    `json:"changed_by_name,omitempty"`
	Note          string    `json:"note"`
	ChangedAt     time.Time `json:"changed_at"`
}

type OrderFilter struct {
	Status     *string
	CustomerID *int64
	Limit      int
	Offset     int
}

type OrderItemInput struct {
	ServiceID int64   `json:"service_id" validate:"required,gt=0"`
	Quantity  float64 `json:"quantity" validate:"required,gt=0"`
}

type CreateOrderRequest struct {
	CustomerID int64            `json:"customer_id" validate:"required,gt=0"`
	Notes      string           `json:"notes"`
	Items      []OrderItemInput `json:"items" validate:"required,min=1,dive"`
}

type UpdateOrderStatusRequest struct {
	NewStatus string `json:"new_status" validate:"required,oneof=diterima diproses siap_diambil selesai dibatalkan"`
	Note      string `json:"note"`
}

type CancelOrderRequest struct {
	Reason string `json:"reason"`
}
