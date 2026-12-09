package repository

import "errors"

// Sentinel errors layer repository.
var (
	ErrNotFound            = errors.New("data tidak ditemukan")
	ErrEmailAlreadyExists  = errors.New("email sudah terdaftar")
	ErrServiceInUse        = errors.New("layanan sedang digunakan dalam pesanan")
)
