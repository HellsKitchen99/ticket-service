package http

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/service"
	"github.com/gin-gonic/gin"
)

const userContextKey = "auth.user"

type AuthService interface {
	Login(login, password string) (string, time.Time, error)
	Authenticate(token string) (domain.User, bool)
}

func RegisterAuthRoutes(router *gin.Engine, auth *service.Auth) {
	router.POST("/auth/login", login(auth))
	protected := router.Group("", authenticate(auth))
	protected.GET("/auth/me", profile)
	protected.GET("/student/me", requireRole(domain.RoleStudent), profile)
	protected.GET("/commandant/me", requireRole(domain.RoleCommandant), profile)
	protected.GET("/commandant/tickets", requireRole(domain.RoleCommandant), demoTickets)
}

func login(auth AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Login    string `json:"login" binding:"required"`
			Password string `json:"password" binding:"required"`
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "login and password are required"})
			return
		}
		signed, expiry, err := auth.Login(input.Login, input.Password)
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not issue access token"})
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"access_token": signed, "token_type": "Bearer", "expires_at": expiry})
	}
}

func authenticate(auth AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.Fields(c.GetHeader("Authorization"))
		if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
			unauthorized(c)
			return
		}
		user, ok := auth.Authenticate(header[1])
		if !ok {
			unauthorized(c)
			return
		}
		c.Set(userContextKey, user)
		c.Next()
	}
}

func unauthorized(c *gin.Context) {
	c.Header("WWW-Authenticate", "Bearer")
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "valid access token required"})
}

func requireRole(role domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.MustGet(userContextKey).(domain.User).Role != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		}
		c.Next()
	}
}

func profile(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, c.MustGet(userContextKey))
}

func demoTickets(c *gin.Context) {
	c.JSON(http.StatusOK, []gin.H{
		{"id": 1, "room": "204", "description": "Не работает розетка", "status": "Новая"},
		{"id": 2, "room": "315", "description": "Протекает кран", "status": "В работе"},
		{"id": 3, "room": "108", "description": "Не закрывается окно", "status": "Выполнена"},
	})
}
