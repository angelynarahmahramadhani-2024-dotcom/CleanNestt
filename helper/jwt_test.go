package helper

import (
	"testing"
)

func TestGenerateAndVerifyToken(t *testing.T) {
	mgr := NewJWTManager()
	token, err := mgr.GenerateToken(7, "kasir")
	if err != nil {
		t.Fatalf("gagal generate token: %v", err)
	}

	claims, err := mgr.VerifyToken(token)
	if err != nil {
		t.Fatalf("token valid ditolak: %v", err)
	}
	if claims.UserID != 7 || claims.Role != "kasir" {
		t.Fatalf("claims tidak sesuai: %+v", claims)
	}
}

func TestVerifyTokenRejectsTampered(t *testing.T) {
	mgr := NewJWTManager()
	token, err := mgr.GenerateToken(1, "admin")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := mgr.VerifyToken(token + "x"); err == nil {
		t.Fatal("token yang dimodifikasi seharusnya ditolak")
	}
}

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "password123") {
		t.Error("password benar harus lolos")
	}
	if VerifyPassword(hash, "salah") {
		t.Error("password salah harus ditolak")
	}
}
