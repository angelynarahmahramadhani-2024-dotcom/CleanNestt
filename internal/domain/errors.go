package domain

import "errors"

// Common Domain Errors
var (
	ErrNotFound                = errors.New("data tidak ditemukan")
	ErrUnauthorized            = errors.New("tidak memiliki akses / token tidak valid")
	ErrForbidden               = errors.New("hak akses tidak mencukupi untuk tindakan ini")
	ErrInvalidInput            = errors.New("input data tidak valid")
	ErrEmailAlreadyExists      = errors.New("email sudah terdaftar dalam sistem")
	ErrInvalidCredentials      = errors.New("email atau password salah")
	ErrInvalidStatusTransition = errors.New("transisi status pesanan tidak valid")
	ErrOrderNotFullyPaid       = errors.New("pesanan belum lunas, tidak dapat diselesaikan")
	ErrServiceInactive         = errors.New("layanan laundry sedang tidak aktif")
	ErrOrderAlreadyCancelled   = errors.New("pesanan sudah dibatalkan sebelumnya")
	ErrPaymentExceedsTotal     = errors.New("jumlah pembayaran melebihi sisa tagihan")
)
