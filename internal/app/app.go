package app

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cleannest/config"
	"cleannest/internal/delivery"
	"cleannest/internal/domain"
	"cleannest/internal/repository"
	"cleannest/internal/usecase"
	"cleannest/pkg/database"
)

// App membungkus seluruh dependensi dan lifecycle HTTP server.
type App struct {
	cfg    *config.Config
	db     *sql.DB
	server *http.Server
}

type repositories struct {
	user     domain.UserRepository
	customer domain.CustomerRepository
	service  domain.ServiceRepository
	order    domain.OrderRepository
	payment  domain.PaymentRepository
}

// New merakit seluruh layer Clean Architecture (repository -> usecase -> delivery).
func New(cfg *config.Config) *App {
	repos, db := initRepositories(cfg)

	jwtTTL := time.Duration(cfg.JWTExpiryHours) * time.Hour
	authUC := usecase.NewAuthUsecaseWithTTL(repos.user, repos.customer, cfg.JWTSecret, jwtTTL)
	customerUC := usecase.NewCustomerUsecase(repos.customer)
	serviceUC := usecase.NewServiceUsecase(repos.service)
	orderUC := usecase.NewOrderUsecase(repos.order, repos.service, repos.customer)
	paymentUC := usecase.NewPaymentUsecase(repos.payment, repos.order)
	reportUC := usecase.NewReportUsecase(repos.payment)

	router := delivery.NewRouter(authUC, customerUC, serviceUC, orderUC, paymentUC, reportUC)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router.SetupRoutes(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &App{
		cfg:    cfg,
		db:     db,
		server: srv,
	}
}

func initRepositories(cfg *config.Config) (repositories, *sql.DB) {
	if cfg.UseSQLDB {
		db, err := database.NewPostgresDB(cfg.GetPostgresDSN())
		if err == nil {
			log.Println("[DATABASE] Terhubung ke PostgreSQL:", cfg.DBName)
			return repositories{
				user:     repository.NewSQLUserRepository(db),
				customer: repository.NewSQLCustomerRepository(db),
				service:  repository.NewSQLServiceRepository(db),
				order:    repository.NewSQLOrderRepository(db),
				payment:  repository.NewSQLPaymentRepository(db),
			}, db
		}
		log.Printf("[DATABASE WARNING] Gagal konek ke PostgreSQL (%v). Fallback ke In-Memory Store.\n", err)
	}

	log.Println("[INFO] Menggunakan In-Memory Data Store (demo/development mode).")
	memStore := repository.NewMemoryStore()
	return repositories{
		user:     repository.NewMemoryUserRepository(memStore),
		customer: repository.NewMemoryCustomerRepository(memStore),
		service:  repository.NewMemoryServiceRepository(memStore),
		order:    repository.NewMemoryOrderRepository(memStore),
		payment:  repository.NewMemoryPaymentRepository(memStore),
	}, nil
}

// Run menjalankan HTTP server dan menunggu sinyal shutdown secara graceful.
func (a *App) Run() {
	go func() {
		log.Printf("[SERVER] CleanNest berjalan di http://localhost:%s\n", a.cfg.AppPort)
		log.Printf("[SERVER] Health check: GET http://localhost:%s/api/v1/health\n", a.cfg.AppPort)
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[SERVER FATAL] Gagal menjalankan server: %v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("[SERVER] Mematikan server secara graceful...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if a.db != nil {
		_ = a.db.Close()
	}

	if err := a.server.Shutdown(ctx); err != nil {
		log.Fatalf("[SERVER FATAL] Shutdown paksa: %v\n", err)
	}
	log.Println("[SERVER] Server CleanNest berhenti dengan aman.")
}
