package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"cleannest/app/model"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

// CreateWithTx menyimpan order, seluruh item, dan log awal dalam transaksi yang sama.
func (r *OrderRepository) CreateWithTx(ctx context.Context, tx pgx.Tx, order *model.Order) error {
	orderQuery := `
		INSERT INTO orders (
			order_code, customer_id, cashier_id, status,
			total_price, paid_amount, payment_status,
			notes, estimated_done_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(), now())
		RETURNING id, created_at, updated_at`

	err := tx.QueryRow(ctx, orderQuery,
		order.OrderCode, order.CustomerID, order.CashierID, order.Status,
		order.TotalPrice, order.PaidAmount, order.PaymentStatus,
		order.Notes, order.EstimatedDoneAt,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return err
	}

	itemQuery := `
		INSERT INTO order_items (order_id, service_id, quantity, unit, price_per_unit, subtotal)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	for i := range order.Items {
		order.Items[i].OrderID = order.ID
		err = tx.QueryRow(ctx, itemQuery,
			order.ID, order.Items[i].ServiceID, order.Items[i].Quantity,
			order.Items[i].Unit, order.Items[i].PricePerUnit, order.Items[i].Subtotal,
		).Scan(&order.Items[i].ID)
		if err != nil {
			return err
		}
	}

	logQuery := `
		INSERT INTO order_status_logs (order_id, old_status, new_status, changed_by, note, changed_at)
		VALUES ($1, $2, $3, $4, $5, now())
		RETURNING id, changed_at`

	var initialLog model.OrderStatusLog
	initialLog.OrderID = order.ID
	initialLog.OldStatus = "-"
	initialLog.NewStatus = order.Status
	initialLog.ChangedBy = order.CashierID
	initialLog.Note = "Pesanan dibuat"

	err = tx.QueryRow(ctx, logQuery,
		initialLog.OrderID, initialLog.OldStatus, initialLog.NewStatus, initialLog.ChangedBy, initialLog.Note,
	).Scan(&initialLog.ID, &initialLog.ChangedAt)
	if err != nil {
		return err
	}
	order.Logs = []model.OrderStatusLog{initialLog}

	return nil
}

func (r *OrderRepository) FindByID(ctx context.Context, id int64) (*model.Order, error) {
	return r.findOne(ctx, r.pool, "o.id = $1", id)
}

func (r *OrderRepository) FindByIDForUpdate(ctx context.Context, tx pgx.Tx, id int64) (*model.Order, error) {
	query := `
		SELECT o.id, o.order_code, o.customer_id, c.name, o.cashier_id, u.name,
		       o.status, o.total_price, o.paid_amount, o.payment_status,
		       o.notes, o.estimated_done_at, o.created_at, o.updated_at
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		JOIN users u ON o.cashier_id = u.id
		WHERE o.id = $1
		FOR UPDATE OF o`

	order := &model.Order{}
	var notes sql.NullString
	err := tx.QueryRow(ctx, query, id).Scan(
		&order.ID, &order.OrderCode, &order.CustomerID, &order.CustomerName,
		&order.CashierID, &order.CashierName, &order.Status,
		&order.TotalPrice, &order.PaidAmount, &order.PaymentStatus,
		&notes, &order.EstimatedDoneAt, &order.CreatedAt, &order.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	order.Notes = notes.String
	return order, nil
}

func (r *OrderRepository) FindByCode(ctx context.Context, code string) (*model.Order, error) {
	return r.findOne(ctx, r.pool, "o.order_code = $1", code)
}

func (r *OrderRepository) findOne(ctx context.Context, db DBTX, whereClause string, arg any) (*model.Order, error) {
	query := fmt.Sprintf(`
		SELECT o.id, o.order_code, o.customer_id, c.name, o.cashier_id, u.name,
		       o.status, o.total_price, o.paid_amount, o.payment_status,
		       o.notes, o.estimated_done_at, o.created_at, o.updated_at
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		JOIN users u ON o.cashier_id = u.id
		WHERE %s`, whereClause)

	order := &model.Order{}
	var notes sql.NullString
	err := db.QueryRow(ctx, query, arg).Scan(
		&order.ID, &order.OrderCode, &order.CustomerID, &order.CustomerName,
		&order.CashierID, &order.CashierName, &order.Status,
		&order.TotalPrice, &order.PaidAmount, &order.PaymentStatus,
		&notes, &order.EstimatedDoneAt, &order.CreatedAt, &order.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	order.Notes = notes.String

	items, err := r.getOrderItems(ctx, db, order.ID)
	if err != nil {
		return nil, err
	}
	order.Items = items

	logs, err := r.getStatusLogs(ctx, db, order.ID)
	if err != nil {
		return nil, err
	}
	order.Logs = logs

	return order, nil
}

func (r *OrderRepository) getOrderItems(ctx context.Context, db DBTX, orderID int64) ([]model.OrderItem, error) {
	query := `
		SELECT oi.id, oi.order_id, oi.service_id, s.name, oi.quantity, oi.unit, oi.price_per_unit, oi.subtotal
		FROM order_items oi
		JOIN services s ON oi.service_id = s.id
		WHERE oi.order_id = $1
		ORDER BY oi.id ASC`

	rows, err := db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.OrderItem, 0)
	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(
			&item.ID, &item.OrderID, &item.ServiceID, &item.ServiceName,
			&item.Quantity, &item.Unit, &item.PricePerUnit, &item.Subtotal,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *OrderRepository) getStatusLogs(ctx context.Context, db DBTX, orderID int64) ([]model.OrderStatusLog, error) {
	query := `
		SELECT osl.id, osl.order_id, osl.old_status, osl.new_status, osl.changed_by, u.name, osl.note, osl.changed_at
		FROM order_status_logs osl
		JOIN users u ON osl.changed_by = u.id
		WHERE osl.order_id = $1
		ORDER BY osl.id ASC`

	rows, err := db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]model.OrderStatusLog, 0)
	for rows.Next() {
		var l model.OrderStatusLog
		var note sql.NullString
		if err := rows.Scan(
			&l.ID, &l.OrderID, &l.OldStatus, &l.NewStatus, &l.ChangedBy, &l.ChangedByName, &note, &l.ChangedAt,
		); err != nil {
			return nil, err
		}
		l.Note = note.String
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func (r *OrderRepository) List(ctx context.Context, filter model.OrderFilter) ([]model.Order, int, error) {
	var conditions []string
	var args []any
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

	whereSQL := ""
	if len(conditions) > 0 {
		whereSQL = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM orders o`+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	query := fmt.Sprintf(`
		SELECT o.id, o.order_code, o.customer_id, c.name, o.cashier_id, u.name,
		       o.status, o.total_price, o.paid_amount, o.payment_status,
		       o.notes, o.estimated_done_at, o.created_at, o.updated_at
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		JOIN users u ON o.cashier_id = u.id
		%s
		ORDER BY o.id DESC
		LIMIT $%d OFFSET $%d`, whereSQL, idx, idx+1)

	args = append(args, limit, filter.Offset)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	orders := make([]model.Order, 0)
	for rows.Next() {
		var o model.Order
		var notes sql.NullString
		if err := rows.Scan(
			&o.ID, &o.OrderCode, &o.CustomerID, &o.CustomerName,
			&o.CashierID, &o.CashierName, &o.Status,
			&o.TotalPrice, &o.PaidAmount, &o.PaymentStatus,
			&notes, &o.EstimatedDoneAt, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		o.Notes = notes.String
		orders = append(orders, o)
	}
	return orders, total, rows.Err()
}

func (r *OrderRepository) UpdateStatusWithTx(ctx context.Context, tx pgx.Tx, id int64, newStatus string) error {
	tag, err := tx.Exec(ctx, `UPDATE orders SET status = $1, updated_at = now() WHERE id = $2`, newStatus, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrderRepository) UpdatePaymentWithTx(ctx context.Context, tx pgx.Tx, id int64, paidAmount float64, paymentStatus string) error {
	tag, err := tx.Exec(ctx,
		`UPDATE orders SET paid_amount = $1, payment_status = $2, updated_at = now() WHERE id = $3`,
		paidAmount, paymentStatus, id,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrderRepository) CreateStatusLogWithTx(ctx context.Context, tx pgx.Tx, log *model.OrderStatusLog) error {
	query := `
		INSERT INTO order_status_logs (order_id, old_status, new_status, changed_by, note, changed_at)
		VALUES ($1, $2, $3, $4, $5, now())
		RETURNING id, changed_at`

	return tx.QueryRow(ctx, query, log.OrderID, log.OldStatus, log.NewStatus, log.ChangedBy, log.Note).
		Scan(&log.ID, &log.ChangedAt)
}
