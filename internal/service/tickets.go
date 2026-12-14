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
	Create(ctx context.Context, studentID, room, description string) (int64, error)
	List(ctx context.Context, filter domain.TicketFilter) ([]domain.Ticket, error)
	GetByID(ctx context.Context, id int64) (domain.Ticket, bool, error)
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

func (s *TicketService) List(
	ctx context.Context,
	filter domain.TicketFilter,
) ([]domain.Ticket, error) {
	filter.Room = strings.TrimSpace(filter.Room)
	filter.Status = strings.TrimSpace(filter.Status)

	if utf8.RuneCountInString(filter.Room) > 20 {
		return nil, ErrInvalidTicketFilter
	}

	switch filter.Status {
	case "", "new", "in_progress", "completed":
	default:
		return nil, ErrInvalidTicketFilter
	}

	return s.repo.List(ctx, filter)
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
