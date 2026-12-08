package repository

import (
	"context"
	"database/sql"
	"errors"
	"cleannest/internal/domain"
	"time"
)

type sqlPaymentRepository struct {
	db *sql.DB
}

func NewSQLPaymentRepository(db *sql.DB) domain.PaymentRepository {
	return &sqlPaymentRepository{db: db}
}

func (r *sqlPaymentRepository) Create(ctx context.Context, p *domain.Payment) error {
	query := `
		INSERT INTO payments (order_id, amount, method, paid_at, received_by)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, paid_at
	`
	now := time.Now()
	return r.db.QueryRowContext(ctx, query,
		p.OrderID,
		p.Amount,
		p.Method,
		now,
		p.ReceivedBy,
	).Scan(&p.ID, &p.PaidAt)
}

func (r *sqlPaymentRepository) GetByID(ctx context.Context, id int64) (*domain.Payment, error) {
	query := `
		SELECT p.id, p.order_id, p.amount, p.method, p.paid_at, p.received_by, u.name
		FROM payments p
		JOIN users u ON p.received_by = u.id
		WHERE p.id = $1
	`
	p := &domain.Payment{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.OrderID,
		&p.Amount,
		&p.Method,
		&p.PaidAt,
		&p.ReceivedBy,
		&p.ReceivedByName,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *sqlPaymentRepository) ListByOrderID(ctx context.Context, orderID int64) ([]domain.Payment, error) {
	query := `
		SELECT p.id, p.order_id, p.amount, p.method, p.paid_at, p.received_by, u.name
		FROM payments p
		JOIN users u ON p.received_by = u.id
		WHERE p.order_id = $1
		ORDER BY p.id ASC
	`
	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	payments := make([]domain.Payment, 0)
	for rows.Next() {
		var p domain.Payment
		if err := rows.Scan(
			&p.ID,
			&p.OrderID,
			&p.Amount,
			&p.Method,
			&p.PaidAt,
			&p.ReceivedBy,
			&p.ReceivedByName,
		); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	return payments, rows.Err()
}

func (r *sqlPaymentRepository) GetRevenueReport(ctx context.Context, start, end time.Time) (*domain.RevenueSummary, error) {
	queryTotal := `
		SELECT COALESCE(SUM(amount), 0), COUNT(DISTINCT order_id)
		FROM payments
		WHERE paid_at >= $1 AND paid_at <= $2
	`
	summary := &domain.RevenueSummary{
		StartDate: start,
		EndDate:   end,
		ByMethod:  make(map[domain.PaymentMethod]float64),
	}

	err := r.db.QueryRowContext(ctx, queryTotal, start, end).Scan(
		&summary.TotalRevenue,
		&summary.TotalOrders,
	)
	if err != nil {
		return nil, err
	}

	queryMethod := `
		SELECT method, COALESCE(SUM(amount), 0)
		FROM payments
		WHERE paid_at >= $1 AND paid_at <= $2
		GROUP BY method
	`
	rows, err := r.db.QueryContext(ctx, queryMethod, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var method domain.PaymentMethod
		var sum float64
		if err := rows.Scan(&method, &sum); err != nil {
			return nil, err
		}
		summary.ByMethod[method] = sum
	}

	return summary, rows.Err()
}
