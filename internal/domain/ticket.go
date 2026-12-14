package domain

import "time"

type Ticket struct {
	ID          int64     `json:"id"`
	StudentID   string    `json:"student_id" db:"student_id"`
	Room        string    `json:"room"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type TicketFilter struct {
	Room   string
	Status string
}
