package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"cleannest/app/model"
)

type ServiceRepository struct {
	pool *pgxpool.Pool
}

func NewServiceRepository(pool *pgxpool.Pool) *ServiceRepository {
	return &ServiceRepository{pool: pool}
}

func (r *ServiceRepository) Create(ctx context.Context, s *model.Service) error {
	query := `
		INSERT INTO services (name, category, unit, price_per_unit, min_qty, estimated_days, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now())
		RETURNING id, created_at`

	return r.pool.QueryRow(ctx, query,
		s.Name, s.Category, s.Unit, s.PricePerUnit, s.MinQty, s.EstimatedDays, s.IsActive,
	).Scan(&s.ID, &s.CreatedAt)
}

func (r *ServiceRepository) FindByID(ctx context.Context, id int64) (*model.Service, error) {
	query := `
		SELECT id, name, category, unit, price_per_unit, min_qty, estimated_days, is_active, created_at
		FROM services
		WHERE id = $1`

	s := &model.Service{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.Name, &s.Category, &s.Unit, &s.PricePerUnit, &s.MinQty, &s.EstimatedDays, &s.IsActive, &s.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *ServiceRepository) List(ctx context.Context, activeOnly bool) ([]model.Service, error) {
	query := `
		SELECT id, name, category, unit, price_per_unit, min_qty, estimated_days, is_active, created_at
		FROM services`
	if activeOnly {
		query += ` WHERE is_active = true`
	}
	query += ` ORDER BY id ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	services := make([]model.Service, 0)
	for rows.Next() {
		var s model.Service
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Category, &s.Unit, &s.PricePerUnit, &s.MinQty, &s.EstimatedDays, &s.IsActive, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, rows.Err()
}

func (r *ServiceRepository) Update(ctx context.Context, s *model.Service) error {
	query := `
		UPDATE services
		SET name = $1, category = $2, unit = $3, price_per_unit = $4, min_qty = $5,
		    estimated_days = $6, is_active = $7
		WHERE id = $8`

	tag, err := r.pool.Exec(ctx, query,
		s.Name, s.Category, s.Unit, s.PricePerUnit, s.MinQty, s.EstimatedDays, s.IsActive, s.ID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ServiceRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM services WHERE id = $1`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrServiceInUse
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
