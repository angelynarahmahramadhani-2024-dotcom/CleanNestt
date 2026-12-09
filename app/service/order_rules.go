package service

import (
	"errors"

	"cleannest/app/model"
)

var (
	ErrInvalidStatusTransition = errors.New("transisi status pesanan tidak valid")
	ErrOrderNotFullyPaid       = errors.New("pesanan belum lunas, tidak dapat diselesaikan")
	ErrOrderAlreadyCancelled   = errors.New("pesanan sudah dibatalkan sebelumnya")
	ErrServiceInactive         = errors.New("layanan laundry sedang tidak aktif")
	ErrPaymentExceedsTotal     = errors.New("jumlah pembayaran melebihi sisa tagihan")
)

// CalculateSubtotal menghitung biaya satu item: quantity x price_per_unit dengan menerapkan min_qty.
func CalculateSubtotal(quantity float64, svc model.Service) float64 {
	billedQty := quantity
	if svc.MinQty > 0 && billedQty < svc.MinQty {
		billedQty = svc.MinQty
	}
	return billedQty * svc.PricePerUnit
}

// ValidateStatusTransition memastikan alur status pesanan berjalan berurutan dan wajib lunas sebelum selesai.
func ValidateStatusTransition(currentStatus, nextStatus, paymentStatus string) error {
	if currentStatus == model.StatusDibatalkan {
		return ErrOrderAlreadyCancelled
	}

	valid := false
	switch currentStatus {
	case model.StatusDiterima:
		valid = nextStatus == model.StatusDiproses
	case model.StatusDiproses:
		valid = nextStatus == model.StatusSiapDiambil
	case model.StatusSiapDiambil:
		valid = nextStatus == model.StatusSelesai
	}
	if !valid {
		return ErrInvalidStatusTransition
	}

	if nextStatus == model.StatusSelesai && paymentStatus != model.PaymentLunas {
		return ErrOrderNotFullyPaid
	}
	return nil
}

// ValidateCancelStatus memastikan pembatalan hanya boleh saat status diterima atau diproses.
func ValidateCancelStatus(currentStatus string) error {
	if currentStatus == model.StatusDibatalkan {
		return ErrOrderAlreadyCancelled
	}
	if currentStatus == model.StatusSiapDiambil || currentStatus == model.StatusSelesai {
		return ErrInvalidStatusTransition
	}
	return nil
}

// ComputePaymentUpdate menghitung total terbayar baru dan status pembayaran (belum/sebagian/lunas).
func ComputePaymentUpdate(totalPrice, paidAmount, newPayment float64) (float64, string, error) {
	remaining := totalPrice - paidAmount
	if newPayment > remaining {
		return 0, "", ErrPaymentExceedsTotal
	}

	newPaid := paidAmount + newPayment
	if newPaid >= totalPrice {
		return newPaid, model.PaymentLunas, nil
	}
	if newPaid > 0 {
		return newPaid, model.PaymentSebagian, nil
	}
	return newPaid, model.PaymentBelum, nil
}
