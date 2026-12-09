package jwt

import (
	"testing"
	"time"

	"cleannest/internal/domain"
)

func TestGenerateAndValidateToken(t *testing.T) {
	mgr := NewManager("secret-test-key", time.Hour)
	user := &domain.User{
		ID:    7,
		Email: "kasir@cleannest.com",
		Name:  "Budi Kasir",
		Role:  domain.RoleCashier,
	}

	token, err := mgr.Generate(user)
	if err != nil {
		t.Fatalf("gagal generate token: %v", err)
	}

	claims, err := mgr.Validate(token)
	if err != nil {
		t.Fatalf("token valid ditolak: %v", err)
	}
	if claims.UserID != user.ID || claims.Role != user.Role || claims.Email != user.Email {
		t.Fatalf("claims tidak sesuai: %+v", claims)
	}
}

func TestValidateRejectsTamperedAndWrongSecret(t *testing.T) {
	mgr := NewManager("secret-a", time.Hour)
	token, err := mgr.Generate(&domain.User{ID: 1, Role: domain.RoleAdmin})
	if err != nil {
		t.Fatal(err)
	}

	otherMgr := NewManager("secret-b", time.Hour)
	if _, err := otherMgr.Validate(token); err == nil {
		t.Fatal("token dari secret berbeda seharusnya ditolak")
	}

	if _, err := mgr.Validate(token + "x"); err == nil {
		t.Fatal("token yang dimodifikasi seharusnya ditolak")
	}
}
