package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
)

// структура + конструктор
type TicketService struct {
	repo TicketRepository
}

func NewTicketService(repo TicketRepository) *TicketService {
	return &TicketService{repo: repo}
}

// добавление нового тикета
var ErrInvalidTicket = errors.New("invalid ticket data")

type TicketRepository interface {
	ListForStudent(ctx context.Context, studentID string, filter domain.TicketFilter) ([]domain.Ticket, error)
	GetForStudent(ctx context.Context, id int64, studentID string) (domain.Ticket, bool, error)
	Create(ctx context.Context, studentID, room, description string) (int64, error)
	List(ctx context.Context, filter domain.TicketFilter) ([]domain.Ticket, error)
	GetByID(ctx context.Context, id int64) (domain.Ticket, bool, error)
	UpdateStatus(ctx context.Context, id int64, currentStatus, newStatus string) (bool, error)
}

func (s *TicketService) Create(
	ctx context.Context,
	studentID, room, description string,
) (int64, error) {
	room = strings.TrimSpace(room)
	description = strings.TrimSpace(description)

	if room == "" || utf8.RuneCountInString(room) > 20 ||
		description == "" || utf8.RuneCountInString(description) > 1000 {
		return 0, ErrInvalidTicket
	}

	return s.repo.Create(ctx, studentID, room, description)
}

// получить все тикеты
var ErrInvalidTicketFilter = errors.New("invalid ticket filter")
var ErrTicketNotFound = errors.New("ticket not found")
var ErrInvalidTicketStatus = errors.New("invalid ticket status")
var ErrStatusTransition = errors.New("ticket status transition is not allowed")

func (s *TicketService) List(
	ctx context.Context,
	filter domain.TicketFilter,
) ([]domain.Ticket, error) {
	filter, err := normalizeTicketFilter(filter)
	if err != nil {
		return nil, err
	}
	return s.repo.List(ctx, filter)
}

func (s *TicketService) ListForStudent(ctx context.Context, studentID string, filter domain.TicketFilter) ([]domain.Ticket, error) {
	filter, err := normalizeTicketFilter(filter)
	if err != nil {
		return nil, err
	}
	if studentID == "" {
		return nil, ErrInvalidTicketFilter
	}
	return s.repo.ListForStudent(ctx, studentID, filter)
}

func normalizeTicketFilter(filter domain.TicketFilter) (domain.TicketFilter, error) {
	filter.Room = strings.TrimSpace(filter.Room)
	filter.Status = strings.TrimSpace(filter.Status)

	if utf8.RuneCountInString(filter.Room) > 20 {
		return domain.TicketFilter{}, ErrInvalidTicketFilter
	}
	switch filter.Status {
	case "", "new", "in_progress", "completed":
		return filter, nil
	default:
		return domain.TicketFilter{}, ErrInvalidTicketFilter
	}
}

func (s *TicketService) GetForStudent(ctx context.Context, id int64, studentID string) (domain.Ticket, error) {
	if studentID == "" {
		return domain.Ticket{}, ErrTicketNotFound
	}
	ticket, found, err := s.repo.GetForStudent(ctx, id, studentID)
	if err != nil {
		return domain.Ticket{}, err
	}
	if !found {
		return domain.Ticket{}, ErrTicketNotFound
	}
	return ticket, nil
}

func (s *TicketService) GetByID(ctx context.Context, id int64) (domain.Ticket, error) {
	ticket, found, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Ticket{}, err
	}
	if !found {
		return domain.Ticket{}, ErrTicketNotFound
	}

	return ticket, nil
}

func (s *TicketService) UpdateStatus(ctx context.Context, id int64, status string) (domain.Ticket, error) {
	var previous string
	switch status {
	case "new":
		return domain.Ticket{}, ErrStatusTransition
	case "in_progress":
		previous = "new"
	case "completed":
		previous = "in_progress"
	default:
		return domain.Ticket{}, ErrInvalidTicketStatus
	}

	ticket, err := s.GetByID(ctx, id)
	if err != nil {
		return domain.Ticket{}, err
	}
	if ticket.Status != previous {
		return domain.Ticket{}, ErrStatusTransition
	}

	updated, err := s.repo.UpdateStatus(ctx, id, previous, status)
	if err != nil {
		return domain.Ticket{}, err
	}
	if !updated {
		return domain.Ticket{}, ErrStatusTransition
	}

	ticket.Status = status
	return ticket, nil
}
