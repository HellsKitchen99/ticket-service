package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/service"
	"github.com/gin-gonic/gin"
)

type testAuth struct {
	AuthService
}

func (testAuth) Authenticate(_ context.Context, token string) (domain.User, bool, error) {
	switch token {
	case "student-token":
		return domain.User{ID: "student-1", Role: domain.RoleStudent}, true, nil
	case "commandant-token":
		return domain.User{ID: "commandant", Role: domain.RoleCommandant}, true, nil
	default:
		return domain.User{}, false, nil
	}
}

type testTicketRepository struct {
	service.TicketRepository
}

func (testTicketRepository) ListForStudent(_ context.Context, studentID string, filter domain.TicketFilter) ([]domain.Ticket, error) {
	if studentID != "student-1" || filter.Status != "new" {
		return nil, fmt.Errorf("unexpected student or filter: %q, %+v", studentID, filter)
	}
	return []domain.Ticket{{ID: 1, StudentID: studentID, Status: "new"}}, nil
}

func (testTicketRepository) GetForStudent(_ context.Context, id int64, studentID string) (domain.Ticket, bool, error) {
	if studentID != "student-1" {
		return domain.Ticket{}, false, fmt.Errorf("unexpected student: %q", studentID)
	}
	if id != 1 {
		return domain.Ticket{}, false, nil
	}
	return domain.Ticket{ID: id, StudentID: studentID, Status: "new"}, true, nil
}

func TestStudentTicketRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterTicketRoutes(router, testAuth{}, service.NewTicketService(testTicketRepository{}))

	cases := []struct {
		name, path, token string
		wantStatus        int
	}{
		{"scoped list", "/student/tickets?status=new&student_id=student-2", "student-token", http.StatusOK},
		{"own ticket", "/student/tickets/1", "student-token", http.StatusOK},
		{"another student's ticket", "/student/tickets/2", "student-token", http.StatusNotFound},
		{"invalid filter", "/student/tickets?status=other", "student-token", http.StatusBadRequest},
		{"commandant", "/student/tickets/1", "commandant-token", http.StatusForbidden},
		{"unauthenticated", "/student/tickets/1", "", http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.token != "" {
				request.Header.Set("Authorization", "Bearer "+tc.token)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", response.Code, tc.wantStatus, response.Body)
			}
		})
	}
}
