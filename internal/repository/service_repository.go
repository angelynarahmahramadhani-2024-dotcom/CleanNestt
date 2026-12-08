package repository

import (
	"context"
	"database/sql"
	"errors"
	"cleannest/internal/domain"
	"time"
)

type sqlServiceRepository struct {
	db *sql.DB
}

func NewSQLServiceRepository(db *sql.DB) domain.ServiceRepository {
	return &sqlServiceRepository{db: db}
}

func (r *sqlServiceRepository) Create(ctx context.Context, s *domain.Service) error {
	query := `
		INSERT INTO services (name, category, unit, price_per_unit, min_qty, estimated_days, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`
	now := time.Now()
	return r.db.QueryRowContext(ctx, query,
		s.Name,
		s.Category,
		s.Unit,
		s.PricePerUnit,
		s.MinQty,
		s.EstimatedDays,
		s.IsActive,
		now,
	).Scan(&s.ID, &s.CreatedAt)
}

func (r *sqlServiceRepository) GetByID(ctx context.Context, id int64) (*domain.Service, error) {
	query := `
		SELECT id, name, category, unit, price_per_unit, min_qty, estimated_days, is_active, created_at
		FROM services
		WHERE id = $1
	`
	s := &domain.Service{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID,
		&s.Name,
		&s.Category,
		&s.Unit,
		&s.PricePerUnit,
		&s.MinQty,
		&s.EstimatedDays,
		&s.IsActive,
		&s.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *sqlServiceRepository) List(ctx context.Context, activeOnly bool) ([]domain.Service, error) {
	query := `
		SELECT id, name, category, unit, price_per_unit, min_qty, estimated_days, is_active, created_at
		FROM services
	`
	if activeOnly {
		query += ` WHERE is_active = true `
	}
	query += ` ORDER BY id ASC `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	services := make([]domain.Service, 0)
	for rows.Next() {
		var s domain.Service
		if err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.Unit, &s.PricePerUnit, &s.MinQty, &s.EstimatedDays, &s.IsActive, &s.CreatedAt); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, rows.Err()
}

func (r *sqlServiceRepository) Update(ctx context.Context, s *domain.Service) error {
	query := `
		UPDATE services
		SET name = $1, category = $2, unit = $3, price_per_unit = $4, min_qty = $5,
		    estimated_days = $6, is_active = $7
		WHERE id = $8
	`
	res, err := r.db.ExecContext(ctx, query, s.Name, s.Category, s.Unit, s.PricePerUnit, s.MinQty, s.EstimatedDays, s.IsActive, s.ID)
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

func (r *sqlServiceRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM services WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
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
