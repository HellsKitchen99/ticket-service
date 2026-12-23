package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpHandlers "github.com/HellsKitchen99/ticket-service/internal/handlers/http"
	"github.com/HellsKitchen99/ticket-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	_ "embed"
)

//go:embed index.html
var indexHTML []byte

//go:embed app.js
var appJS []byte

func NewRouter(auth *service.Auth) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	httpHandlers.RegisterAuthRoutes(router, auth)
	router.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})
	router.GET("/app.js", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/javascript; charset=utf-8", appJS)
	})
	return router
}

type Server struct {
	server *http.Server
	addr   string
}

func NewServer(addr string, readingTimeout time.Duration, handler http.Handler) *Server {
	server := &http.Server{
		Handler:     handler,
		ReadTimeout: readingTimeout,
		Addr:        addr,
	}
	return &Server{
		server: server,
		addr:   addr,
	}
}

func (s *Server) RunServer() error {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	errorChan := make(chan error, 1)
	defer signal.Stop(stop)

	go func() {
		defer close(errorChan)
		ln, err := net.Listen("tcp", s.addr)
		if err != nil {
			errorChan <- err
			return
		}

		logrus.Infof("Server has been started on port %v\n", s.addr)
		if err := s.server.Serve(ln); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				errorChan <- err
			}
		}
	}()

	select {
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
		defer cancel()
		if err := s.server.Shutdown(ctx); err != nil {
			return err
		}
		logrus.Info("Server has been shutdown properly\n")
	case err := <-errorChan:
		return err
	}
	return nil
}
