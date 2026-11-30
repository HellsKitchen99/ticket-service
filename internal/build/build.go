package build

import (
	"github.com/HellsKitchen99/ticket-service/internal/config"
	"github.com/HellsKitchen99/ticket-service/internal/security"
	"github.com/HellsKitchen99/ticket-service/internal/server"
	"github.com/HellsKitchen99/ticket-service/internal/service"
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
	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return err
	}
	tokens := security.NewJWT(authConfig.Secret, authConfig.AccessTokenTTL)
	authService, err := service.NewAuth(tokens, authConfig.StudentPassword, authConfig.CommandantPassword)
	if err != nil {
		return err
	}
	server := server.NewServer(serverConfig.Addr, serverConfig.ServerRequestReadingTimeout, server.NewRouter(authService))
	if err := server.RunServer(); err != nil {
		return err
	}
	return nil
}
