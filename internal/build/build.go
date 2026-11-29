package build

import (
	"github.com/HellsKitchen99/ticket-service/internal/config"
	"github.com/HellsKitchen99/ticket-service/internal/server"
)

func Run() error {
	// env load
	if err := config.LoadEnv(); err != nil {
		return err
	}

	// server config load
	serverConfig, err := config.LoadServerConfig()
	if err != nil {
		return err
	}
	server := server.NewServer(serverConfig.Addr, serverConfig.ServerRequestReadingTimeout)
	if err := server.RunServer(); err != nil {
		return err
	}
	return nil
}
