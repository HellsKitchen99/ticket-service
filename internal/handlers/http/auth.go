package http

import (
	"context"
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
	Register(ctx context.Context, login, password, confirmation string) error
	Login(ctx context.Context, login, password string) (string, time.Time, error)
	Authenticate(ctx context.Context, token string) (domain.User, bool, error)
}

func RegisterAuthRoutes(router *gin.Engine, auth AuthService) {
	router.POST("/auth/login", login(auth))
	router.POST("/auth/register", register(auth))
	protected := router.Group("", authenticate(auth))
	protected.GET("/auth/me", profile)
	protected.GET("/student/me", requireRole(domain.RoleStudent), profile)
	protected.GET("/commandant/me", requireRole(domain.RoleCommandant), profile)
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
		signed, expiry, err := auth.Login(c.Request.Context(), input.Login, input.Password)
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
		user, ok, err := auth.Authenticate(c.Request.Context(), header[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Не удалось проверить учётную запись."})
			return
		}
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

func register(auth AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Login        string `json:"login" binding:"required"`
			Password     string `json:"password" binding:"required"`
			Confirmation string `json:"password_confirmation" binding:"required"`
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите логин, пароль и подтверждение пароля."})
			return
		}
		err := auth.Register(c.Request.Context(), input.Login, input.Password, input.Confirmation)
		switch {
		case errors.Is(err, service.ErrInvalidRegistration):
			c.JSON(http.StatusBadRequest, gin.H{"error": "Логин: от 3 до 32 латинских букв, цифр, дефисов или подчёркиваний. Пароли должны совпадать, длина пароля — от 8 символов до 72 байт."})
		case errors.Is(err, service.ErrLoginTaken):
			c.JSON(http.StatusConflict, gin.H{"error": "Выберите другой логин."})
		case err != nil:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать учётную запись."})
		default:
			c.Status(http.StatusCreated)
		}
	}
}
