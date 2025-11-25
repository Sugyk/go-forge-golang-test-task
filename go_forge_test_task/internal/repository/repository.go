package repository

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) NumberAddRepository(ctx context.Context, value int) error {
	var id int
	query := `INSERT INTO numbers (value) VALUES ($1) RETURNING id`
	err := r.db.GetContext(ctx, &id, query, value)
	return err
}

func (r *Repository) NumberListRepository(ctx context.Context) ([]int, error) {
	var numbers []int
	query := `SELECT value FROM numbers ORDER BY value ASC`
	err := r.db.SelectContext(ctx, &numbers, query)
	if err == sql.ErrNoRows {
		return []int{}, nil
	}
	return numbers, err
}
