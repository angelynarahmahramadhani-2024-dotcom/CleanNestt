package route

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"cleannest/app/model"
	"cleannest/app/repository"
	"cleannest/app/service"
	"cleannest/helper"
	mw "cleannest/middleware"
)

type Dependencies struct {
	RedisClient *redis.Client
}

// Register mendaftarkan seluruh route CleanNest (tanpa controller/handler).
func Register(app *fiber.App, pool *pgxpool.Pool, deps Dependencies) {
	logger := slog.Default()
	jwtMgr := helper.NewJWTManager()

	userRepo := repository.NewUserRepository(pool)
	customerRepo := repository.NewCustomerRepository(pool)
	serviceRepo := repository.NewServiceRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	paymentRepo := repository.NewPaymentRepository(pool)
	outboxRepo := repository.NewOutboxRepository(pool)
	txManager := repository.NewTxManager(pool)

	authSvc := service.NewAuthService(userRepo, customerRepo, txManager, jwtMgr, logger)
	customerSvc := service.NewCustomerService(customerRepo, logger)
	serviceSvc := service.NewServiceCatalogService(serviceRepo, deps.RedisClient, logger)
	orderSvc := service.NewOrderService(orderRepo, serviceRepo, customerRepo, outboxRepo, txManager, logger)
	paymentSvc := service.NewPaymentService(paymentRepo, orderRepo, outboxRepo, txManager, logger)
	reportSvc := service.NewReportService(paymentRepo, logger)

	app.Get("/", func(c *fiber.Ctx) error {
		return helper.Success(c, fiber.StatusOK, "CleanNest Backend Laundry API", map[string]any{
			"status":       "online",
			"architecture": "Clean Architecture (Fiber + PostgreSQL + Redis + Outbox Worker)",
		})
	})

	api := app.Group("/api/v1")

	// Health check (PostgreSQL + Redis)
	api.Get("/health", healthCheck(pool, deps.RedisClient))

	// Auth (Public)
	auth := api.Group("/auth", mw.RequireJSON)
	auth.Post("/register", authSvc.Register)
	auth.Post("/login", authSvc.Login)

	// Public Catalog & Order Tracking
	api.Get("/services", serviceSvc.List)
	api.Get("/orders/track", orderSvc.TrackByCode)

	// Admin Routes
	admin := api.Group("/admin", mw.AuthRequired(jwtMgr), mw.RequireRole(model.RoleAdmin))
	admin.Post("/cashiers", mw.RequireJSON, authSvc.CreateCashier)
	admin.Get("/cashiers", authSvc.ListCashiers)
	admin.Delete("/cashiers/:id", authSvc.DeleteCashier)

	admin.Post("/services", mw.RequireJSON, serviceSvc.Create)
	admin.Put("/services/:id", mw.RequireJSON, serviceSvc.Update)
	admin.Delete("/services/:id", serviceSvc.Delete)

	admin.Get("/reports/daily", reportSvc.Daily)
	admin.Get("/reports/monthly", reportSvc.Monthly)

	// Kasir & Admin - Customers
	staff := mw.RequireRole(model.RoleAdmin, model.RoleCashier)
	customers := api.Group("/customers", mw.AuthRequired(jwtMgr), staff)
	customers.Post("/", mw.RequireJSON, customerSvc.Create)
	customers.Get("/", customerSvc.List)
	customers.Get("/:id", customerSvc.Get)

	// Kasir & Admin - Orders
	orders := api.Group("/orders", mw.AuthRequired(jwtMgr))
	orders.Post("/", staff, mw.RequireJSON, orderSvc.Create)
	orders.Get("/", staff, orderSvc.List)
	orders.Patch("/:id/status", staff, mw.RequireJSON, orderSvc.UpdateStatus)
	orders.Post("/:id/cancel", staff, orderSvc.Cancel)
	orders.Get("/:id", orderSvc.Get) // Admin, Kasir, atau Pelanggan pemilik order

	// Kasir & Admin - Payments
	payments := api.Group("/payments", mw.AuthRequired(jwtMgr), staff)
	payments.Post("/", mw.RequireJSON, paymentSvc.Record)
	payments.Get("/order/:orderId", paymentSvc.ListByOrder)

	// Pelanggan - Own Orders
	api.Get("/customer/orders", mw.AuthRequired(jwtMgr), mw.RequireRole(model.RoleCustomer), orderSvc.ListMine)
}

func healthCheck(pool *pgxpool.Pool, rdb *redis.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()

		if pool == nil {
			return helper.ServiceUnavailable("PostgreSQL belum tersambung")
		}
		if err := pool.Ping(ctx); err != nil {
			return helper.ServiceUnavailable("PostgreSQL tidak dapat dihubungi")
		}

		redisStatus := "disconnected"
		if rdb != nil {
			if err := rdb.Ping(ctx).Err(); err == nil {
				redisStatus = "connected"
			}
		}

		return helper.Success(c, fiber.StatusOK, "CleanNest Backend Laundry API running smoothly", fiber.Map{
			"status":   "healthy",
			"postgres": "connected",
			"redis":    redisStatus,
		})
	}
}
