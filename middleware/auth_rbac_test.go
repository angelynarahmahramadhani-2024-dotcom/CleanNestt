package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"cleannest/helper"
	mw "cleannest/middleware"
)

func TestAuthAndRoleMiddleware(t *testing.T) {
	jwtMgr := helper.NewJWTManager()
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			var appErr *helper.AppError
			if errors.As(err, &appErr) {
				return c.SendStatus(appErr.Status)
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		},
	})
	app.Get("/admin", mw.AuthRequired(jwtMgr), mw.RequireRole("admin"), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	// Tanpa token -> 401
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}

	// Token kasir akses endpoint admin -> 403
	kasirToken, _ := jwtMgr.GenerateToken(2, "kasir")
	req = httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+kasirToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}

	// Token admin -> 200
	adminToken, _ := jwtMgr.GenerateToken(1, "admin")
	req = httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}
