package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"cleannest/internal/domain"
	"strings"
	"time"
)

type sqlOrderRepository struct {
	db *sql.DB
}

func NewSQLOrderRepository(db *sql.DB) domain.OrderRepository {
	return &sqlOrderRepository{db: db}
}

func (r *sqlOrderRepository) Create(ctx context.Context, order *domain.Order) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now()
	orderQuery := `
		INSERT INTO orders (
			order_code, customer_id, cashier_id, status,
			total_price, paid_amount, payment_status,
			notes, estimated_done_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRowContext(ctx, orderQuery,
		order.OrderCode,
		order.CustomerID,
		order.CashierID,
		order.Status,
		order.TotalPrice,
		order.PaidAmount,
		order.PaymentStatus,
		order.Notes,
		order.EstimatedDoneAt,
		now,
		now,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return err
	}

	itemQuery := `
		INSERT INTO order_items (order_id, service_id, quantity, unit, price_per_unit, subtotal)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	for i := range order.Items {
		order.Items[i].OrderID = order.ID
		err = tx.QueryRowContext(ctx, itemQuery,
			order.ID,
			order.Items[i].ServiceID,
			order.Items[i].Quantity,
			order.Items[i].Unit,
			order.Items[i].PricePerUnit,
			order.Items[i].Subtotal,
		).Scan(&order.Items[i].ID)
		if err != nil {
			return err
		}
	}

	logQuery := `
		INSERT INTO order_status_logs (order_id, old_status, new_status, changed_by, note, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, changed_at
	`
	var logID int64
	var changedAt time.Time
	err = tx.QueryRowContext(ctx, logQuery,
		order.ID,
		"-",
		order.Status,
		order.CashierID,
		"Pesanan dibuat",
		now,
	).Scan(&logID, &changedAt)
	if err != nil {
		return err
	}

	order.Logs = append(order.Logs, domain.OrderStatusLog{
		ID:        logID,
		OrderID:   order.ID,
		OldStatus: "-",
		NewStatus: order.Status,
		ChangedBy: order.CashierID,
		Note:      "Pesanan dibuat",
		ChangedAt: changedAt,
	})

	return tx.Commit()
}

func (r *sqlOrderRepository) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	return r.getOne(ctx, "o.id = $1", id)
}

func (r *sqlOrderRepository) GetByCode(ctx context.Context, orderCode string) (*domain.Order, error) {
	return r.getOne(ctx, "o.order_code = $1", orderCode)
}

func (r *sqlOrderRepository) getOne(ctx context.Context, whereClause string, arg interface{}) (*domain.Order, error) {
	query := fmt.Sprintf(`
		SELECT o.id, o.order_code, o.customer_id, c.name as customer_name,
		       o.cashier_id, u.name as cashier_name, o.status,
		       o.total_price, o.paid_amount, o.payment_status,
		       o.notes, o.estimated_done_at, o.created_at, o.updated_at
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		JOIN users u ON o.cashier_id = u.id
		WHERE %s
	`, whereClause)

	order := &domain.Order{}
	var notes sql.NullString
	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&order.ID,
		&order.OrderCode,
		&order.CustomerID,
		&order.CustomerName,
		&order.CashierID,
		&order.CashierName,
		&order.Status,
		&order.TotalPrice,
		&order.PaidAmount,
		&order.PaymentStatus,
		&notes,
		&order.EstimatedDoneAt,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	order.Notes = notes.String

	items, err := r.getOrderItems(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	order.Items = items

	logs, err := r.GetStatusLogs(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	order.Logs = logs

	return order, nil
}

func (r *sqlOrderRepository) getOrderItems(ctx context.Context, orderID int64) ([]domain.OrderItem, error) {
	query := `
		SELECT oi.id, oi.order_id, oi.service_id, s.name, oi.quantity, oi.unit, oi.price_per_unit, oi.subtotal
		FROM order_items oi
		JOIN services s ON oi.service_id = s.id
		WHERE oi.order_id = $1
	`
	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.OrderItem, 0)
	for rows.Next() {
		var item domain.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ServiceID, &item.ServiceName, &item.Quantity, &item.Unit, &item.PricePerUnit, &item.Subtotal); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *sqlOrderRepository) List(ctx context.Context, filter domain.OrderFilter) ([]domain.Order, error) {
	query := `
		SELECT o.id, o.order_code, o.customer_id, c.name,
		       o.cashier_id, u.name, o.status,
		       o.total_price, o.paid_amount, o.payment_status,
		       o.notes, o.estimated_done_at, o.created_at, o.updated_at
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		JOIN users u ON o.cashier_id = u.id
	`
	var conditions []string
	var args []interface{}
	idx := 1

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("o.status = $%d", idx))
		args = append(args, *filter.Status)
		idx++
	}
	if filter.CustomerID != nil {
		conditions = append(conditions, fmt.Sprintf("o.customer_id = $%d", idx))
		args = append(args, *filter.CustomerID)
		idx++
	}
	if filter.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("o.created_at >= $%d", idx))
		args = append(args, *filter.StartDate)
		idx++
	}
	if filter.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("o.created_at <= $%d", idx))
		args = append(args, *filter.EndDate)
		idx++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY o.id DESC "

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", idx, idx+1)
	args = append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]domain.Order, 0)
	for rows.Next() {
		var o domain.Order
		var notes sql.NullString
		if err := rows.Scan(
			&o.ID,
			&o.OrderCode,
			&o.CustomerID,
			&o.CustomerName,
			&o.CashierID,
			&o.CashierName,
			&o.Status,
			&o.TotalPrice,
			&o.PaidAmount,
			&o.PaymentStatus,
			&notes,
			&o.EstimatedDoneAt,
			&o.CreatedAt,
			&o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		o.Notes = notes.String
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *sqlOrderRepository) UpdateStatus(ctx context.Context, id int64, newStatus domain.OrderStatus) error {
	query := `
		UPDATE orders
		SET status = $1, updated_at = $2
		WHERE id = $3
	`
	res, err := r.db.ExecContext(ctx, query, newStatus, time.Now(), id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *sqlOrderRepository) UpdatePayment(ctx context.Context, id int64, paidAmount float64, paymentStatus domain.PaymentStatus) error {
	query := `
		UPDATE orders
		SET paid_amount = $1, payment_status = $2, updated_at = $3
		WHERE id = $4
	`
	res, err := r.db.ExecContext(ctx, query, paidAmount, paymentStatus, time.Now(), id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *sqlOrderRepository) CreateStatusLog(ctx context.Context, log *domain.OrderStatusLog) error {
	query := `
		INSERT INTO order_status_logs (order_id, old_status, new_status, changed_by, note, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, changed_at
	`
	now := time.Now()
	return r.db.QueryRowContext(ctx, query,
		log.OrderID,
		log.OldStatus,
		log.NewStatus,
		log.ChangedBy,
		log.Note,
		now,
	).Scan(&log.ID, &log.ChangedAt)
}

func (r *sqlOrderRepository) GetStatusLogs(ctx context.Context, orderID int64) ([]domain.OrderStatusLog, error) {
	query := `
		SELECT osl.id, osl.order_id, osl.old_status, osl.new_status, osl.changed_by, u.name, osl.note, osl.changed_at
		FROM order_status_logs osl
		JOIN users u ON osl.changed_by = u.id
		WHERE osl.order_id = $1
		ORDER BY osl.id ASC
	`
	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]domain.OrderStatusLog, 0)
	for rows.Next() {
		var l domain.OrderStatusLog
		var note sql.NullString
		if err := rows.Scan(
			&l.ID,
			&l.OrderID,
			&l.OldStatus,
			&l.NewStatus,
			&l.ChangedBy,
			&l.ChangedByName,
			&note,
			&l.ChangedAt,
		); err != nil {
			return nil, err
		}
		l.Note = note.String
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
