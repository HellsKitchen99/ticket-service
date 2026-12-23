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
	return r.list(ctx, filter, "")
}

func (r *TicketRepository) ListForStudent(ctx context.Context, studentID string, filter domain.TicketFilter) ([]domain.Ticket, error) {
	return r.list(ctx, filter, studentID)
}

func (r *TicketRepository) list(ctx context.Context, filter domain.TicketFilter, studentID string) ([]domain.Ticket, error) {
	const query = `
		SELECT id, student_id, room, description, status, created_at
		FROM tickets
		WHERE ($1 = '' OR room = $1)
		  AND ($2 = '' OR status = $2)
		  AND ($3 = '' OR student_id = $3)
		ORDER BY id DESC
	`

	rows, err := r.db.Query(ctx, query, filter.Room, filter.Status, studentID)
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
	return r.getByID(ctx, id, "")
}

func (r *TicketRepository) GetForStudent(ctx context.Context, id int64, studentID string) (domain.Ticket, bool, error) {
	return r.getByID(ctx, id, studentID)
}

func (r *TicketRepository) getByID(ctx context.Context, id int64, studentID string) (domain.Ticket, bool, error) {
	const query = `
		SELECT id, student_id, room, description, status, created_at
		FROM tickets
		WHERE id = $1 AND ($2 = '' OR student_id = $2)
	`

	var ticket domain.Ticket
	err := r.db.QueryRow(ctx, query, id, studentID).Scan(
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

func (r *TicketRepository) UpdateStatus(
	ctx context.Context,
	id int64,
	currentStatus, newStatus string,
) (bool, error) {
	const query = `
		UPDATE tickets
		SET status = $3
		WHERE id = $1 AND status = $2
	`

	result, err := r.db.Exec(ctx, query, id, currentStatus, newStatus)
	if err != nil {
		return false, fmt.Errorf("update ticket %d status: %w", id, err)
	}

	return result.RowsAffected() == 1, nil
}
