package domain

import (
	"context"
	"time"
)

// ServiceUnit adalah satuan penghitungan harga layanan.
type ServiceUnit string

const (
	UnitKg  ServiceUnit = "kg"  // laundry kiloan
	UnitPcs ServiceUnit = "pcs" // laundry satuan (jas, bed cover, sepatu, dll.)
	UnitM2  ServiceUnit = "m2"  // laundry per luas (karpet, gorden)
)

// ServiceCategory mengelompokkan jenis layanan laundry.
type ServiceCategory string

const (
	CategoryKiloan ServiceCategory = "kiloan"
	CategorySatuan ServiceCategory = "satuan"
	CategoryKhusus ServiceCategory = "khusus"
)

func (u ServiceUnit) IsValid() bool {
	return u == UnitKg || u == UnitPcs || u == UnitM2
}

func (c ServiceCategory) IsValid() bool {
	return c == CategoryKiloan || c == CategorySatuan || c == CategoryKhusus
}

type Service struct {
	ID            int64           `json:"id"`
	Name          string          `json:"name"`
	Category      ServiceCategory `json:"category"`
	Unit          ServiceUnit     `json:"unit"`
	PricePerUnit  float64         `json:"price_per_unit"`
	MinQty        float64         `json:"min_qty"`
	EstimatedDays int             `json:"estimated_days"`
	IsActive      bool            `json:"is_active"`
	CreatedAt     time.Time       `json:"created_at"`
}

type ServiceRepository interface {
	Create(ctx context.Context, service *Service) error
	GetByID(ctx context.Context, id int64) (*Service, error)
	List(ctx context.Context, activeOnly bool) ([]Service, error)
	Update(ctx context.Context, service *Service) error
	Delete(ctx context.Context, id int64) error
}
