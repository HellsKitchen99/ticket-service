package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/joho/godotenv"
)

func LoadEnv() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

type AuthConfig struct {
	Secret             []byte
	AccessTokenTTL     time.Duration
	StudentPassword    string
	CommandantPassword string
}

func LoadAuthConfig() (AuthConfig, error) {
	secret, err := base64.StdEncoding.DecodeString(os.Getenv("JWT_SECRET_BASE64"))
	if err != nil || len(secret) < 32 {
		return AuthConfig{}, fmt.Errorf("JWT_SECRET_BASE64 must encode at least 32 bytes")
	}

	ttl := 15 * time.Minute
	if value := os.Getenv("JWT_ACCESS_TOKEN_TTL"); value != "" {
		ttl, err = time.ParseDuration(value)
		if err != nil || ttl < time.Second {
			return AuthConfig{}, fmt.Errorf("JWT_ACCESS_TOKEN_TTL must be a duration of at least 1s")
		}
	}

	studentPassword := os.Getenv("STUDENT_PASSWORD")
	commandantPassword := os.Getenv("COMMANDANT_PASSWORD")
	if studentPassword == "" || commandantPassword == "" || studentPassword == commandantPassword {
		return AuthConfig{}, fmt.Errorf("STUDENT_PASSWORD and COMMANDANT_PASSWORD must be set and distinct")
	}

	return AuthConfig{
		Secret: secret, AccessTokenTTL: ttl,
		StudentPassword: studentPassword, CommandantPassword: commandantPassword,
	}, nil
}

func LoadServerConfig() (domain.ServerConfig, error) {
	serverConfig := domain.ServerConfig{}
	serverAddress := os.Getenv("SERVER_ADDRESS")
	if serverAddress == "" {
		return serverConfig, domain.ErrServerAddressEmpty
	}

	serverRequestReadingTimeoutString := os.Getenv("SERVER_REQUEST_READING_TIMEOUT")
	if serverRequestReadingTimeoutString == "" {
		return serverConfig, domain.ErrServerRequestReadingTimeoutEmpty
	}
	serverRequestReadingTimeout, err := time.ParseDuration(serverRequestReadingTimeoutString)
	if err != nil {
		return serverConfig, domain.ErrServerRequestReadingTimeoutInvalid
	}

	serverConfig.Addr = serverAddress
	serverConfig.ServerRequestReadingTimeout = serverRequestReadingTimeout
	return serverConfig, nil
}
