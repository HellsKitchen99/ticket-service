package domain

import "time"

// server config
type ServerConfig struct {
	Addr                        string
	ServerRequestReadingTimeout time.Duration
}
