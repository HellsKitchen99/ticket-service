package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type TicketCreator interface {
	Create(ctx context.Context, studentID, room, description string) (int64, error)
}

func RegisterTicketRoutes(router *gin.Engine, auth AuthService, tickets TicketCreator) {
	router.POST(
		"/student/tickets",
		authenticate(auth),
		requireRole(domain.RoleStudent),
		createTicket(tickets),
	)
}

func createTicket(tickets TicketCreator) gin.HandlerFunc {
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
