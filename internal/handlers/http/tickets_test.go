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

// Auth service mock
type MockAuthService struct {
	AuthService
	AuthenticateFn         func(ctx context.Context, token string) (domain.User, bool, error)
	AuthenticateFnIsCalled bool
}

func (m *MockAuthService) Authenticate(ctx context.Context, token string) (domain.User, bool, error) {
	m.AuthenticateFnIsCalled = true
	if m.AuthenticateFn != nil {
		return m.AuthenticateFn(ctx, token)
	}
	return domain.User{}, false, nil
}

// Ticket repository mock
type MockTicketRepository struct {
	service.TicketRepository
	ListForStudentFn         func(ctx context.Context, studentID string, filter domain.TicketFilter) ([]domain.Ticket, error)
	ListForStudentFnIsCalled bool
	GetForStudentFn          func(ctx context.Context, id int64, studentID string) (domain.Ticket, bool, error)
	GetForStudentFnIsCalled  bool
}

func (m *MockTicketRepository) ListForStudent(ctx context.Context, studentID string, filter domain.TicketFilter) ([]domain.Ticket, error) {
	m.ListForStudentFnIsCalled = true
	if m.ListForStudentFn != nil {
		return m.ListForStudentFn(ctx, studentID, filter)
	}
	return nil, nil
}

func (m *MockTicketRepository) GetForStudent(ctx context.Context, id int64, studentID string) (domain.Ticket, bool, error) {
	m.GetForStudentFnIsCalled = true
	if m.GetForStudentFn != nil {
		return m.GetForStudentFn(ctx, id, studentID)
	}
	return domain.Ticket{}, false, nil
}

// Test ListForStudent - Success
func TestListForStudentSuccess(t *testing.T) {
	// preparing
	gin.SetMode(gin.TestMode)

	mockAuthService := &MockAuthService{
		AuthenticateFn: func(ctx context.Context, token string) (domain.User, bool, error) {
			return domain.User{
				ID:   "student-1",
				Role: domain.RoleStudent,
			}, true, nil
		},
	}

	mockTicketRepository := &MockTicketRepository{
		ListForStudentFn: func(ctx context.Context, studentID string, filter domain.TicketFilter) ([]domain.Ticket, error) {
			if studentID != "student-1" || filter.Status != "new" {
				return nil, fmt.Errorf("unexpected student or filter: %q, %+v", studentID, filter)
			}
			return []domain.Ticket{
				{ID: 1, StudentID: studentID, Status: "new"},
			}, nil
		},
	}

	router := gin.New()
	ticketService := service.NewTicketService(mockTicketRepository)
	RegisterTicketRoutes(router, mockAuthService, ticketService)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/student/tickets?status=new&student_id=student-2", nil)
	req.Header.Set("Authorization", "Bearer student-token")

	expectedCode := http.StatusOK

	// test
	router.ServeHTTP(rec, req)

	// assert
	if rec.Code != expectedCode {
		t.Errorf("expected code was %v, got %v", expectedCode, rec.Code)
	}
	if !mockAuthService.AuthenticateFnIsCalled {
		t.Errorf("auth service was not called")
	}
	if !mockTicketRepository.ListForStudentFnIsCalled {
		t.Errorf("ticket repository was not called")
	}
}

// Test GetForStudent - Success
func TestGetForStudentSuccess(t *testing.T) {
	// preparing
	gin.SetMode(gin.TestMode)

	mockAuthService := &MockAuthService{
		AuthenticateFn: func(ctx context.Context, token string) (domain.User, bool, error) {
			return domain.User{
				ID:   "student-1",
				Role: domain.RoleStudent,
			}, true, nil
		},
	}

	mockTicketRepository := &MockTicketRepository{
		GetForStudentFn: func(ctx context.Context, id int64, studentID string) (domain.Ticket, bool, error) {
			if id != 1 || studentID != "student-1" {
				return domain.Ticket{}, false, fmt.Errorf("unexpected ticket or student")
			}
			return domain.Ticket{
				ID:        id,
				StudentID: studentID,
				Status:    "new",
			}, true, nil
		},
	}

	router := gin.New()
	ticketService := service.NewTicketService(mockTicketRepository)
	RegisterTicketRoutes(router, mockAuthService, ticketService)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/student/tickets/1", nil)
	req.Header.Set("Authorization", "Bearer student-token")

	expectedCode := http.StatusOK

	// test
	router.ServeHTTP(rec, req)

	// assert
	if rec.Code != expectedCode {
		t.Errorf("expected code was %v, got %v", expectedCode, rec.Code)
	}
	if !mockAuthService.AuthenticateFnIsCalled {
		t.Errorf("auth service was not called")
	}
	if !mockTicketRepository.GetForStudentFnIsCalled {
		t.Errorf("ticket repository was not called")
	}
}

// Test GetForStudent - Ticket not found
func TestGetForStudentNotFound(t *testing.T) {
	// preparing
	gin.SetMode(gin.TestMode)

	mockAuthService := &MockAuthService{
		AuthenticateFn: func(ctx context.Context, token string) (domain.User, bool, error) {
			return domain.User{
				ID:   "student-1",
				Role: domain.RoleStudent,
			}, true, nil
		},
	}

	mockTicketRepository := &MockTicketRepository{
		GetForStudentFn: func(ctx context.Context, id int64, studentID string) (domain.Ticket, bool, error) {
			if id != 2 || studentID != "student-1" {
				return domain.Ticket{}, false, fmt.Errorf("unexpected ticket or student")
			}
			return domain.Ticket{}, false, nil
		},
	}

	router := gin.New()
	ticketService := service.NewTicketService(mockTicketRepository)
	RegisterTicketRoutes(router, mockAuthService, ticketService)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/student/tickets/2", nil)
	req.Header.Set("Authorization", "Bearer student-token")

	expectedCode := http.StatusNotFound

	// test
	router.ServeHTTP(rec, req)

	// assert
	if rec.Code != expectedCode {
		t.Errorf("expected code was %v, got %v", expectedCode, rec.Code)
	}
	if !mockAuthService.AuthenticateFnIsCalled {
		t.Errorf("auth service was not called")
	}
	if !mockTicketRepository.GetForStudentFnIsCalled {
		t.Errorf("ticket repository was not called")
	}
}

// Test ListForStudent - Invalid filter
func TestListForStudentInvalidFilter(t *testing.T) {
	// preparing
	gin.SetMode(gin.TestMode)

	mockAuthService := &MockAuthService{
		AuthenticateFn: func(ctx context.Context, token string) (domain.User, bool, error) {
			return domain.User{
				ID:   "student-1",
				Role: domain.RoleStudent,
			}, true, nil
		},
	}

	mockTicketRepository := &MockTicketRepository{}

	router := gin.New()
	ticketService := service.NewTicketService(mockTicketRepository)
	RegisterTicketRoutes(router, mockAuthService, ticketService)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/student/tickets?status=other", nil)
	req.Header.Set("Authorization", "Bearer student-token")

	expectedCode := http.StatusBadRequest

	// test
	router.ServeHTTP(rec, req)

	// assert
	if rec.Code != expectedCode {
		t.Errorf("expected code was %v, got %v", expectedCode, rec.Code)
	}
	if !mockAuthService.AuthenticateFnIsCalled {
		t.Errorf("auth service was not called")
	}
	if mockTicketRepository.ListForStudentFnIsCalled {
		t.Errorf("ticket repository was called")
	}
}

// Test GetForStudent - Forbidden
func TestGetForStudentForbidden(t *testing.T) {
	// preparing
	gin.SetMode(gin.TestMode)

	mockAuthService := &MockAuthService{
		AuthenticateFn: func(ctx context.Context, token string) (domain.User, bool, error) {
			return domain.User{
				ID:   "commandant",
				Role: domain.RoleCommandant,
			}, true, nil
		},
	}

	mockTicketRepository := &MockTicketRepository{}

	router := gin.New()
	ticketService := service.NewTicketService(mockTicketRepository)
	RegisterTicketRoutes(router, mockAuthService, ticketService)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/student/tickets/1", nil)
	req.Header.Set("Authorization", "Bearer commandant-token")

	expectedCode := http.StatusForbidden

	// test
	router.ServeHTTP(rec, req)

	// assert
	if rec.Code != expectedCode {
		t.Errorf("expected code was %v, got %v", expectedCode, rec.Code)
	}
	if !mockAuthService.AuthenticateFnIsCalled {
		t.Errorf("auth service was not called")
	}
	if mockTicketRepository.GetForStudentFnIsCalled {
		t.Errorf("ticket repository was called")
	}
}

// Test GetForStudent - Unauthorized
func TestGetForStudentUnauthorized(t *testing.T) {
	// preparing
	gin.SetMode(gin.TestMode)

	mockAuthService := &MockAuthService{}
	mockTicketRepository := &MockTicketRepository{}

	router := gin.New()
	ticketService := service.NewTicketService(mockTicketRepository)
	RegisterTicketRoutes(router, mockAuthService, ticketService)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/student/tickets/1", nil)

	expectedCode := http.StatusUnauthorized

	// test
	router.ServeHTTP(rec, req)

	// assert
	if rec.Code != expectedCode {
		t.Errorf("expected code was %v, got %v", expectedCode, rec.Code)
	}
	if mockAuthService.AuthenticateFnIsCalled {
		t.Errorf("auth service was called")
	}
	if mockTicketRepository.GetForStudentFnIsCalled {
		t.Errorf("ticket repository was called")
	}
}
