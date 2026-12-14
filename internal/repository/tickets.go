package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TicketRepository struct {
	db *pgxpool.Pool
}

func NewTicketRepository(db *pgxpool.Pool) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) Create(
	ctx context.Context,
	studentID, room, description string,
) (int64, error) {
	const query = `
		INSERT INTO tickets (student_id, room, description)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	var id int64
	if err := r.db.QueryRow(ctx, query, studentID, room, description).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert ticket: %w", err)
	}

	return id, nil
}
