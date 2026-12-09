package service

import (
	"errors"
	"testing"

	"cleannest/app/model"
)

func TestCalculateSubtotalWithMinQty(t *testing.T) {
	reguler := model.Service{PricePerUnit: 7000, MinQty: 3}
	if got := CalculateSubtotal(2, reguler); got != 21000 {
		t.Fatalf("2 kg dengan min 3 kg harus 21000, dapat %.2f", got)
	}
	if got := CalculateSubtotal(5, reguler); got != 35000 {
		t.Fatalf("5 kg harus 35000, dapat %.2f", got)
	}

	karpet := model.Service{PricePerUnit: 15000, MinQty: 0}
	if got := CalculateSubtotal(4.5, karpet); got != 67500 {
		t.Fatalf("4.5 m2 karpet harus 67500, dapat %.2f", got)
	}
}

func TestValidateStatusTransitionRules(t *testing.T) {
	if err := ValidateStatusTransition(model.StatusDiterima, model.StatusSiapDiambil, model.PaymentBelum); !errors.Is(err, ErrInvalidStatusTransition) {
		t.Fatalf("lompat status harus ErrInvalidStatusTransition, dapat %v", err)
	}
	if err := ValidateStatusTransition(model.StatusSiapDiambil, model.StatusSelesai, model.PaymentSebagian); !errors.Is(err, ErrOrderNotFullyPaid) {
		t.Fatalf("selesai sebelum lunas harus ErrOrderNotFullyPaid, dapat %v", err)
	}
	if err := ValidateStatusTransition(model.StatusSiapDiambil, model.StatusSelesai, model.PaymentLunas); err != nil {
		t.Fatalf("order lunas harus bisa selesai, dapat %v", err)
	}
}

func TestComputePaymentUpdate(t *testing.T) {
	paid, status, err := ComputePaymentUpdate(88500, 0, 50000)
	if err != nil || paid != 50000 || status != model.PaymentSebagian {
		t.Fatalf("DP harus sebagian, dapat paid=%.2f status=%s err=%v", paid, status, err)
	}

	paid, status, err = ComputePaymentUpdate(88500, 50000, 38500)
	if err != nil || paid != 88500 || status != model.PaymentLunas {
		t.Fatalf("pelunasan harus lunas, dapat paid=%.2f status=%s err=%v", paid, status, err)
	}

	if _, _, err := ComputePaymentUpdate(88500, 50000, 50000); !errors.Is(err, ErrPaymentExceedsTotal) {
		t.Fatalf("kelebihan bayar harus ErrPaymentExceedsTotal, dapat %v", err)
	}
}
