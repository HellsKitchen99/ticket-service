package config

import (
	"os"
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/joho/godotenv"
)

func LoadEnv() error {
	if err := godotenv.Load(); err != nil {
		return err
	}
	return nil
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
