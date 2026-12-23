package build

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/config"
	"github.com/HellsKitchen99/ticket-service/internal/domain"
	httpHandlers "github.com/HellsKitchen99/ticket-service/internal/handlers/http"
	"github.com/HellsKitchen99/ticket-service/internal/repository"
	"github.com/HellsKitchen99/ticket-service/internal/security"
	"github.com/HellsKitchen99/ticket-service/internal/server"
	"github.com/HellsKitchen99/ticket-service/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Run() error {
	if err := config.LoadEnv(); err != nil {
		return err
	}

	serverConfig, err := config.LoadServerConfig()
	if err != nil {
		return err
	}

	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return err
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	tokens := security.NewJWT(authConfig.Secret, authConfig.AccessTokenTTL)
	authService := service.NewAuth(tokens, repository.NewUsers(db))
	if err := authService.SeedAccount(ctx, domain.RoleCommandant, authConfig.CommandantPassword); err != nil {
		return fmt.Errorf("seed commandant: %w", err)
	}
	if authConfig.StudentPassword != "" {
		if err := authService.SeedAccount(ctx, domain.RoleStudent, authConfig.StudentPassword); err != nil {
			return fmt.Errorf("seed legacy student: %w", err)
		}
	}
	cancel()

	ticketRepo := repository.NewTicketRepository(db)
	ticketService := service.NewTicketService(ticketRepo)

	router := server.NewRouter(authService)
	httpHandlers.RegisterTicketRoutes(router, authService, ticketService)

	appServer := server.NewServer(
		serverConfig.Addr,
		serverConfig.ServerRequestReadingTimeout,
		router,
	)
	return appServer.RunServer()
}
