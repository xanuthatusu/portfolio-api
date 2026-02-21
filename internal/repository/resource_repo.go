package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"portfolio-api/internal/model"
	"portfolio-api/internal/tenant"
)

type ResourceRepository struct {
	pool *pgxpool.Pool
}

func NewResourceRepository(pool *pgxpool.Pool) *ResourceRepository {
	return &ResourceRepository{pool: pool}
}

func (r *ResourceRepository) List(ctx context.Context) ([]model.Resource, error) {
	tenantID := tenant.MustFromContext(ctx)
	query := `
		SELECT id, tenant_id, name, description, status, created_at, updated_at
		FROM resources
		WHERE tenant_id = $1
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listing resources: %w", err)
	}
	defer rows.Close()

	var resources []model.Resource
	for rows.Next() {
		var res model.Resource
		if err := rows.Scan(&res.ID, &res.TenantID, &res.Name, &res.Description, &res.Status, &res.CreatedAt, &res.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning resource: %w", err)
		}
		resources = append(resources, res)
	}
	return resources, nil
}

func (r *ResourceRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Resource, error) {
	tenantID := tenant.MustFromContext(ctx)
	query := `
		SELECT id, tenant_id, name, description, status, created_at, updated_at
		FROM resources
		WHERE id = $1 AND tenant_id = $2`

	res := &model.Resource{}
	err := r.pool.QueryRow(ctx, query, id, tenantID).
		Scan(&res.ID, &res.TenantID, &res.Name, &res.Description, &res.Status, &res.CreatedAt, &res.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("getting resource: %w", err)
	}
	return res, nil
}

func (r *ResourceRepository) Create(ctx context.Context, res *model.Resource) error {
	tenantID := tenant.MustFromContext(ctx)
	res.TenantID = tenantID
	query := `
		INSERT INTO resources (tenant_id, name, description, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, res.TenantID, res.Name, res.Description, res.Status).
		Scan(&res.ID, &res.CreatedAt, &res.UpdatedAt)
	if err != nil {
		return fmt.Errorf("creating resource: %w", err)
	}
	return nil
}

func (r *ResourceRepository) Update(ctx context.Context, res *model.Resource) error {
	tenantID := tenant.MustFromContext(ctx)
	query := `
		UPDATE resources
		SET name = $1, description = $2, status = $3, updated_at = NOW()
		WHERE id = $4 AND tenant_id = $5
		RETURNING updated_at`
	err := r.pool.QueryRow(ctx, query, res.Name, res.Description, res.Status, res.ID, tenantID).
		Scan(&res.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("resource not found")
		}
		return fmt.Errorf("updating resource: %w", err)
	}
	return nil
}

func (r *ResourceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tenantID := tenant.MustFromContext(ctx)
	query := `DELETE FROM resources WHERE id = $1 AND tenant_id = $2`
	result, err := r.pool.Exec(ctx, query, id, tenantID)
	if err != nil {
		return fmt.Errorf("deleting resource: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("resource not found")
	}
	return nil
}
