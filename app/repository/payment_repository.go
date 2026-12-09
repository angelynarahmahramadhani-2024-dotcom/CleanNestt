package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"cleannest/app/model"
)

type PaymentRepository struct {
	pool *pgxpool.Pool
}

func NewPaymentRepository(pool *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{pool: pool}
}

func (r *PaymentRepository) CreateWithTx(ctx context.Context, tx pgx.Tx, p *model.Payment) error {
	query := `
		INSERT INTO payments (order_id, amount, method, paid_at, received_by)
		VALUES ($1, $2, $3, now(), $4)
		RETURNING id, paid_at`

	return tx.QueryRow(ctx, query, p.OrderID, p.Amount, p.Method, p.ReceivedBy).
		Scan(&p.ID, &p.PaidAt)
}

func (r *PaymentRepository) ListByOrderID(ctx context.Context, orderID int64) ([]model.Payment, error) {
	query := `
		SELECT p.id, p.order_id, p.amount, p.method, p.paid_at, p.received_by, u.name
		FROM payments p
		JOIN users u ON p.received_by = u.id
		WHERE p.order_id = $1
		ORDER BY p.id ASC`

	rows, err := r.pool.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	payments := make([]model.Payment, 0)
	for rows.Next() {
		var p model.Payment
		if err := rows.Scan(&p.ID, &p.OrderID, &p.Amount, &p.Method, &p.PaidAt, &p.ReceivedBy, &p.ReceivedByName); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	return payments, rows.Err()
}

func (r *PaymentRepository) GetRevenueReport(ctx context.Context, start, end time.Time) (*model.RevenueSummary, error) {
	summary := &model.RevenueSummary{
		StartDate: start,
		EndDate:   end,
		ByMethod:  make(map[string]float64),
	}

	queryTotal := `
		SELECT COALESCE(SUM(amount), 0), COUNT(DISTINCT order_id)
		FROM payments
		WHERE paid_at >= $1 AND paid_at <= $2`
	if err := r.pool.QueryRow(ctx, queryTotal, start, end).Scan(&summary.TotalRevenue, &summary.TotalOrders); err != nil {
		return nil, err
	}

	queryMethod := `
		SELECT method, COALESCE(SUM(amount), 0)
		FROM payments
		WHERE paid_at >= $1 AND paid_at <= $2
		GROUP BY method`
	rows, err := r.pool.Query(ctx, queryMethod, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var method string
		var sum float64
		if err := rows.Scan(&method, &sum); err != nil {
			return nil, err
		}
		summary.ByMethod[method] = sum
	}
	return summary, rows.Err()
}
