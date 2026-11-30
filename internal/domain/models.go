package domain

import "time"

// server config
type ServerConfig struct {
	Addr                        string
	ServerRequestReadingTimeout time.Duration
}

type Role string

const (
	RoleStudent    Role = "student"
	RoleCommandant Role = "commandant"
)

type User struct {
	ID    string `json:"id"`
	Login string `json:"login"`
	Role  Role   `json:"role"`
}
