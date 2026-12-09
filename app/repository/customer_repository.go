package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"cleannest/app/model"
)

type CustomerRepository struct {
	pool *pgxpool.Pool
}

func NewCustomerRepository(pool *pgxpool.Pool) *CustomerRepository {
	return &CustomerRepository{pool: pool}
}

func (r *CustomerRepository) CreateWithDB(ctx context.Context, db DBTX, c *model.Customer) error {
	query := `
		INSERT INTO customers (user_id, name, phone, address, created_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, created_at`

	return db.QueryRow(ctx, query, c.UserID, c.Name, c.Phone, c.Address).
		Scan(&c.ID, &c.CreatedAt)
}

func (r *CustomerRepository) Create(ctx context.Context, c *model.Customer) error {
	return r.CreateWithDB(ctx, r.pool, c)
}

func scanCustomer(row pgx.Row) (*model.Customer, error) {
	c := &model.Customer{}
	var addr sql.NullString
	err := row.Scan(&c.ID, &c.UserID, &c.Name, &c.Phone, &addr, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	c.Address = addr.String
	return c, nil
}

func (r *CustomerRepository) FindByID(ctx context.Context, id int64) (*model.Customer, error) {
	query := `SELECT id, user_id, name, phone, address, created_at FROM customers WHERE id = $1`
	c, err := scanCustomer(r.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CustomerRepository) FindByUserID(ctx context.Context, userID int64) (*model.Customer, error) {
	query := `SELECT id, user_id, name, phone, address, created_at FROM customers WHERE user_id = $1`
	c, err := scanCustomer(r.pool.QueryRow(ctx, query, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CustomerRepository) List(ctx context.Context, limit, offset int) ([]model.Customer, int, error) {
	if limit <= 0 {
		limit = 20
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM customers`).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, user_id, name, phone, address, created_at
		FROM customers
		ORDER BY id DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	customers := make([]model.Customer, 0)
	for rows.Next() {
		c, err := scanCustomer(rows)
		if err != nil {
			return nil, 0, err
		}
		customers = append(customers, *c)
	}
	return customers, total, rows.Err()
}
