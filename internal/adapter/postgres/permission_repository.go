package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PermissionRepository struct {
	pool *pgxpool.Pool
}

type rolePermissionsRow struct {
	Role        string
	Permissions []string
}

func NewPermissionRepository(pool *pgxpool.Pool) *PermissionRepository {
	return &PermissionRepository{pool: pool}
}

func (r *PermissionRepository) ListRolePermissions(ctx context.Context) (map[string][]string, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT r.code, COALESCE(
			array_agg(rp.permission_code) FILTER (WHERE rp.permission_code IS NOT NULL),
			ARRAY[]::text[]
		)
		FROM roles r
		LEFT JOIN role_permissions rp ON rp.role_code = r.code
		GROUP BY r.code`,
	)
	if err != nil {
		return nil, fmt.Errorf("query role permissions: %w", classifyPostgresError(err))
	}

	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[rolePermissionsRow])
	if err != nil {
		return nil, fmt.Errorf("read role permissions: %w", classifyPostgresError(err))
	}

	rolePermissions := make(map[string][]string, len(items))
	for _, item := range items {
		rolePermissions[item.Role] = item.Permissions
	}

	return rolePermissions, nil
}
