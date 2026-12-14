package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/jackc/pgx/v5"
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

func (r *TicketRepository) List(
	ctx context.Context,
	filter domain.TicketFilter,
) ([]domain.Ticket, error) {
	const query = `
		SELECT id, student_id, room, description, status, created_at
		FROM tickets
		WHERE ($1 = '' OR room = $1)
		  AND ($2 = '' OR status = $2)
		ORDER BY id DESC
	`

	rows, err := r.db.Query(ctx, query, filter.Room, filter.Status)
	if err != nil {
		return nil, fmt.Errorf("query tickets: %w", err)
	}

	tickets, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Ticket])
	if err != nil {
		return nil, fmt.Errorf("read tickets: %w", err)
	}

	return tickets, nil
}

func (r *TicketRepository) GetByID(
	ctx context.Context,
	id int64,
) (domain.Ticket, bool, error) {
	const query = `
		SELECT id, student_id, room, description, status, created_at
		FROM tickets
		WHERE id = $1
	`

	var ticket domain.Ticket
	err := r.db.QueryRow(ctx, query, id).Scan(
		&ticket.ID,
		&ticket.StudentID,
		&ticket.Room,
		&ticket.Description,
		&ticket.Status,
		&ticket.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Ticket{}, false, nil
	}
	if err != nil {
		return domain.Ticket{}, false, fmt.Errorf("query ticket %d: %w", id, err)
	}

	return ticket, true, nil
}
