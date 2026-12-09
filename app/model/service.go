package model

import "time"

const (
	UnitKg  = "kg"
	UnitPcs = "pcs"
	UnitM2  = "m2"

	CategoryKiloan = "kiloan"
	CategorySatuan = "satuan"
	CategoryKhusus = "khusus"
)

type Service struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Category      string    `json:"category"`
	Unit          string    `json:"unit"`
	PricePerUnit  float64   `json:"price_per_unit"`
	MinQty        float64   `json:"min_qty"`
	EstimatedDays int       `json:"estimated_days"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateServiceRequest struct {
	Name          string  `json:"name" validate:"required,min=2,max=100"`
	Category      string  `json:"category" validate:"required,oneof=kiloan satuan khusus"`
	Unit          string  `json:"unit" validate:"required,oneof=kg pcs m2"`
	PricePerUnit  float64 `json:"price_per_unit" validate:"required,gt=0"`
	MinQty        float64 `json:"min_qty" validate:"gte=0"`
	EstimatedDays int     `json:"estimated_days" validate:"required,gt=0"`
	IsActive      *bool   `json:"is_active,omitempty"`
}

type UpdateServiceRequest struct {
	Name          string   `json:"name"`
	Category      *string  `json:"category,omitempty" validate:"omitempty,oneof=kiloan satuan khusus"`
	Unit          *string  `json:"unit,omitempty" validate:"omitempty,oneof=kg pcs m2"`
	PricePerUnit  *float64 `json:"price_per_unit,omitempty" validate:"omitempty,gt=0"`
	MinQty        *float64 `json:"min_qty,omitempty" validate:"omitempty,gte=0"`
	EstimatedDays *int     `json:"estimated_days,omitempty" validate:"omitempty,gt=0"`
	IsActive      *bool    `json:"is_active,omitempty"`
}
