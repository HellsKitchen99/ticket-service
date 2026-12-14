package http

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type TicketService interface {
	Create(ctx context.Context, studentID, room, description string) (int64, error)
	List(ctx context.Context, filter domain.TicketFilter) ([]domain.Ticket, error)
	GetByID(ctx context.Context, id int64) (domain.Ticket, error)
}

func RegisterTicketRoutes(router *gin.Engine, auth AuthService, tickets TicketService) {
	router.POST(
		"/student/tickets",
		authenticate(auth),
		requireRole(domain.RoleStudent),
		createTicket(tickets),
	)

	commandant := router.Group(
		"/commandant/tickets",
		authenticate(auth),
		requireRole(domain.RoleCommandant),
	)
	commandant.GET("", listTickets(tickets))
	commandant.GET("/:id", getTicket(tickets))
}

func createTicket(tickets TicketService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Room        string `json:"room"`
			Description string `json:"description"`
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные заявки."})
			return
		}

		student := c.MustGet(userContextKey).(domain.User)
		id, err := tickets.Create(c.Request.Context(), student.ID, input.Room, input.Description)
		if errors.Is(err, service.ErrInvalidTicket) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Укажи комнату (до 20 символов) и описание (до 1000 символов).",
			})
			return
		}
		if err != nil {
			logrus.WithError(err).Error("could not save ticket")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сохранить заявку."})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"id": id, "status": "new"})
	}
}

func listTickets(tickets TicketService) gin.HandlerFunc {
	return func(c *gin.Context) {
		filter := domain.TicketFilter{
			Room:   c.Query("room"),
			Status: c.Query("status"),
		}

		result, err := tickets.List(c.Request.Context(), filter)
		if errors.Is(err, service.ErrInvalidTicketFilter) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный фильтр."})
			return
		}
		if err != nil {
			logrus.WithError(err).Error("could not list tickets")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось загрузить заявки."})
			return
		}

		if result == nil {
			result = []domain.Ticket{}
		}
		c.JSON(http.StatusOK, result)
	}
}

func getTicket(tickets TicketService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный номер заявки."})
			return
		}

		ticket, err := tickets.GetByID(c.Request.Context(), id)
		if errors.Is(err, service.ErrTicketNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Заявка не найдена."})
			return
		}
		if err != nil {
			logrus.WithError(err).Error("could not get ticket")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось загрузить заявку."})
			return
		}

		c.JSON(http.StatusOK, ticket)
	}
}
