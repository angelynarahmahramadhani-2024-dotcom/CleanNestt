package service

import (
	"context"
	"log/slog"
	"os"

	"cleannest/app/model"
	"cleannest/app/repository"
	"cleannest/helper"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// SeedDefaultAccounts memastikan akun admin dan kasir default tersedia saat startup.
func SeedDefaultAccounts(ctx context.Context, userRepo *repository.UserRepository, logger *slog.Logger) {
	if userRepo == nil {
		return
	}

	defaults := []struct {
		name  string
		email string
		pass  string
		role  string
	}{
		{
			name:  envOrDefault("ADMIN_NAME", "Admin CleanNest"),
			email: envOrDefault("ADMIN_EMAIL", "admin@cleannest.com"),
			pass:  envOrDefault("ADMIN_PASSWORD", "password123"),
			role:  model.RoleAdmin,
		},
		{
			name:  "Budi Kasir",
			email: "kasir@cleannest.com",
			pass:  "password123",
			role:  model.RoleCashier,
		},
	}

	for _, acc := range defaults {
		existing, err := userRepo.FindByEmail(ctx, acc.email)
		if err != nil {
			logger.Warn("seed account gagal cek email", slog.String("email", acc.email), slog.String("error", err.Error()))
			continue
		}
		if existing != nil {
			continue
		}

		hash, err := helper.HashPassword(acc.pass)
		if err != nil {
			logger.Warn("seed account gagal hash password", slog.String("email", acc.email), slog.String("error", err.Error()))
			continue
		}

		u := &model.User{
			Name:         acc.name,
			Email:        acc.email,
			PasswordHash: hash,
			Role:         acc.role,
		}
		if err := userRepo.Create(ctx, u); err != nil {
			logger.Warn("seed account gagal simpan user", slog.String("email", acc.email), slog.String("error", err.Error()))
			continue
		}
		logger.Info("akun default berhasil di-seed", slog.String("email", acc.email), slog.String("role", acc.role))
	}
}
