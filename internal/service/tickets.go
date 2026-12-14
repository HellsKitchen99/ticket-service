package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrInvalidTicket = errors.New("invalid ticket data")

type TicketRepository interface {
	Create(ctx context.Context, studentID, room, description string) (int64, error)
}

type TicketService struct {
	repo TicketRepository
}

func NewTicketService(repo TicketRepository) *TicketService {
	return &TicketService{repo: repo}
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
