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
	ListForStudent(ctx context.Context, studentID string, filter domain.TicketFilter) ([]domain.Ticket, error)
	GetForStudent(ctx context.Context, id int64, studentID string) (domain.Ticket, error)
	Create(ctx context.Context, studentID, room, description string) (int64, error)
	List(ctx context.Context, filter domain.TicketFilter) ([]domain.Ticket, error)
	GetByID(ctx context.Context, id int64) (domain.Ticket, error)
	UpdateStatus(ctx context.Context, id int64, status string) (domain.Ticket, error)
}

func RegisterTicketRoutes(router *gin.Engine, auth AuthService, tickets TicketService) {
	student := router.Group("/student/tickets", authenticate(auth), requireRole(domain.RoleStudent))
	student.POST("", createTicket(tickets))
	student.GET("", listTickets(tickets, true))
	student.GET("/:id", getTicket(tickets, true))

	commandant := router.Group(
		"/commandant/tickets",
		authenticate(auth),
		requireRole(domain.RoleCommandant),
	)
	commandant.GET("", listTickets(tickets, false))
	commandant.GET("/:id", getTicket(tickets, false))
	commandant.PATCH("/:id/status", updateTicketStatus(tickets))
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

func listTickets(tickets TicketService, ownOnly bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		filter := domain.TicketFilter{
			Room:   c.Query("room"),
			Status: c.Query("status"),
		}

		var result []domain.Ticket
		var err error
		if ownOnly {
			student := c.MustGet(userContextKey).(domain.User)
			result, err = tickets.ListForStudent(c.Request.Context(), student.ID, filter)
		} else {
			result, err = tickets.List(c.Request.Context(), filter)
		}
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

func getTicket(tickets TicketService, ownOnly bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный номер заявки."})
			return
		}

		var ticket domain.Ticket
		if ownOnly {
			student := c.MustGet(userContextKey).(domain.User)
			ticket, err = tickets.GetForStudent(c.Request.Context(), id, student.ID)
		} else {
			ticket, err = tickets.GetByID(c.Request.Context(), id)
		}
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

func updateTicketStatus(tickets TicketService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный номер заявки."})
			return
		}

		var input struct {
			Status string `json:"status" binding:"required"`
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите новый статус заявки."})
			return
		}

		ticket, err := tickets.UpdateStatus(c.Request.Context(), id, input.Status)
		switch {
		case errors.Is(err, service.ErrInvalidTicketStatus):
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный статус заявки."})
		case errors.Is(err, service.ErrTicketNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Заявка не найдена."})
		case errors.Is(err, service.ErrStatusTransition):
			c.JSON(http.StatusConflict, gin.H{"error": "Переход недоступен. Откройте заявку заново."})
		case err != nil:
			logrus.WithError(err).Error("could not update ticket status")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось изменить статус заявки."})
		default:
			c.JSON(http.StatusOK, ticket)
		}
	}
}
