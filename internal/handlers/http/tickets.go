package http

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

func RegisterTicketRoutes(router *gin.Engine, auth *service.Auth, db *pgxpool.Pool) {
	router.POST(
		"/student/tickets",
		authenticate(auth),
		requireRole(domain.RoleStudent),
		createTicket(db),
	)
}

func createTicket(db *pgxpool.Pool) gin.HandlerFunc {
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

		room := strings.TrimSpace(input.Room)
		description := strings.TrimSpace(input.Description)
		if room == "" || utf8.RuneCountInString(room) > 20 ||
			description == "" || utf8.RuneCountInString(description) > 1000 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Укажи комнату (до 20 символов) и описание (до 1000 символов).",
			})
			return
		}

		student := c.MustGet(userContextKey).(domain.User)

		var id int64
		err := db.QueryRow(c.Request.Context(), `
			INSERT INTO tickets (student_id, room, description)
			VALUES ($1, $2, $3)
			RETURNING id
		`, student.ID, room, description).Scan(&id)
		if err != nil {
			logrus.WithError(err).Error("could not save ticket")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сохранить заявку."})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"id": id, "status": "new"})
	}
}
