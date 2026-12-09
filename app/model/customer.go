package model

import "time"

type Customer struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id,omitempty"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateCustomerRequest struct {
	UserID  *int64 `json:"user_id,omitempty"`
	Name    string `json:"name" validate:"required,min=2,max=150"`
	Phone   string `json:"phone" validate:"required,min=6,max=30"`
	Address string `json:"address"`
}
