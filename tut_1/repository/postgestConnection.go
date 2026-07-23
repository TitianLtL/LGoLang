package repository

import (
	"database/sql"
	"fmt"
)

type RoleRepository struct {
	DB *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{DB: db}
}

func (r *RoleRepository) GetRoles() ([]Role, error) {
	query := "select id, name from public.ab_role"

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("repository query failed: %w", err)
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var ro Role
		if err := rows.Scan(&ro.ID, &ro.name); err != nil {
			return nil, fmt.Errorf("repository scan failed: %w", err)
		}
		roles = append(roles, ro)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository row iteration failed: %w", err)
	}

	return roles, nil
}
func (r *RoleRepository) CreateRole(id int64, name string) (int64, error) {
	query := "INSERT INTO  public.ab_role (id ,name) VALUES ($1,$2)"
	result, err := r.DB.Exec(query, id, name)
	if err != nil {
		return 0, fmt.Errorf("failed to insert role: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rowsAffected, nil

}

type Role struct {
	ID   int
	name string
}
