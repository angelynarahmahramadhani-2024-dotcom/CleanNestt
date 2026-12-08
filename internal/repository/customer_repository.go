package repository

import (
	"context"
	"database/sql"
	"errors"
	"cleannest/internal/domain"
	"time"
)

type sqlCustomerRepository struct {
	db *sql.DB
}

func NewSQLCustomerRepository(db *sql.DB) domain.CustomerRepository {
	return &sqlCustomerRepository{db: db}
}

func (r *sqlCustomerRepository) Create(ctx context.Context, c *domain.Customer) error {
	query := `
		INSERT INTO customers (user_id, name, phone, address, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	now := time.Now()
	return r.db.QueryRowContext(ctx, query,
		c.UserID,
		c.Name,
		c.Phone,
		c.Address,
		now,
	).Scan(&c.ID, &c.CreatedAt)
}

func scanCustomer(scanner interface{ Scan(...interface{}) error }) (*domain.Customer, error) {
	c := &domain.Customer{}
	var addr sql.NullString
	err := scanner.Scan(
		&c.ID,
		&c.UserID,
		&c.Name,
		&c.Phone,
		&addr,
		&c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.Address = addr.String
	return c, nil
}

func (r *sqlCustomerRepository) GetByID(ctx context.Context, id int64) (*domain.Customer, error) {
	query := `
		SELECT id, user_id, name, phone, address, created_at
		FROM customers
		WHERE id = $1
	`
	c, err := scanCustomer(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *sqlCustomerRepository) GetByUserID(ctx context.Context, userID int64) (*domain.Customer, error) {
	query := `
		SELECT id, user_id, name, phone, address, created_at
		FROM customers
		WHERE user_id = $1
	`
	c, err := scanCustomer(r.db.QueryRowContext(ctx, query, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *sqlCustomerRepository) GetByPhone(ctx context.Context, phone string) (*domain.Customer, error) {
	query := `
		SELECT id, user_id, name, phone, address, created_at
		FROM customers
		WHERE phone = $1
	`
	c, err := scanCustomer(r.db.QueryRowContext(ctx, query, phone))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *sqlCustomerRepository) List(ctx context.Context, limit, offset int) ([]domain.Customer, error) {
	if limit <= 0 {
		limit = 20
	}
	query := `
		SELECT id, user_id, name, phone, address, created_at
		FROM customers
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	customers := make([]domain.Customer, 0)
	for rows.Next() {
		c, err := scanCustomer(rows)
		if err != nil {
			return nil, err
		}
		customers = append(customers, *c)
	}
	return customers, rows.Err()
}

func (r *sqlCustomerRepository) Update(ctx context.Context, c *domain.Customer) error {
	query := `
		UPDATE customers
		SET name = $1, phone = $2, address = $3
		WHERE id = $4
	`
	res, err := r.db.ExecContext(ctx, query, c.Name, c.Phone, c.Address, c.ID)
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
