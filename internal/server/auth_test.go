package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/security"
	"github.com/HellsKitchen99/ticket-service/internal/server"
	"github.com/HellsKitchen99/ticket-service/internal/service"
	"github.com/golang-jwt/jwt/v5"
)

type MockUserRepository struct {
	service.UserRepository

	SeedFn                func(context.Context, domain.User, []byte) error
	SeedFnIsCalled        bool
	FindByLoginFn         func(context.Context, string) (domain.User, []byte, bool, error)
	FindByLoginFnIsCalled bool
	FindByIDFn            func(context.Context, string) (domain.User, bool, error)
	FindByIDFnIsCalled    bool
}

func (m *MockUserRepository) Seed(ctx context.Context, user domain.User, hash []byte) error {
	m.SeedFnIsCalled = true
	return m.SeedFn(ctx, user, hash)
}

func (m *MockUserRepository) FindByLogin(ctx context.Context, login string) (domain.User, []byte, bool, error) {
	m.FindByLoginFnIsCalled = true
	return m.FindByLoginFn(ctx, login)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id string) (domain.User, bool, error) {
	m.FindByIDFnIsCalled = true
	return m.FindByIDFn(ctx, id)
}

type testAccount struct {
	user domain.User
	hash []byte
}

func prepareRouter(t *testing.T) (http.Handler, *MockUserRepository, []byte) {
	t.Helper()

	secret := bytes.Repeat([]byte{1}, 32)
	accounts := make(map[string]testAccount)

	mockUserRepo := &MockUserRepository{
		SeedFn: func(ctx context.Context, user domain.User, hash []byte) error {
			accounts[user.Login] = testAccount{user, hash}
			return nil
		},
		FindByLoginFn: func(ctx context.Context, login string) (domain.User, []byte, bool, error) {
			account, ok := accounts[login]
			return account.user, account.hash, ok, nil
		},
		FindByIDFn: func(ctx context.Context, id string) (domain.User, bool, error) {
			for _, account := range accounts {
				if account.user.ID == id {
					return account.user, true, nil
				}
			}
			return domain.User{}, false, nil
		},
	}

	auth := service.NewAuth(security.NewJWT(secret, time.Minute), mockUserRepo)

	for _, role := range []domain.Role{domain.RoleStudent, domain.RoleCommandant} {
		if err := auth.SeedAccount(context.Background(), role, string(role)+"-test"); err != nil {
			t.Fatal(err)
		}
	}

	return server.NewRouter(auth), mockUserRepo, secret
}

func sendRequest(t *testing.T, router http.Handler, method, path, body, token string, expectedCode int) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != expectedCode {
		t.Fatalf("expected code was %v, got %v, body = %s",
			expectedCode, rec.Code, rec.Body)
	}

	return rec
}

func loginForTest(t *testing.T, router http.Handler, role string) string {
	t.Helper()

	body := `{"login":"` + role + `","password":"` + role + `-test","role":"commandant"}`

	rec := sendRequest(t, router, http.MethodPost,
		"/auth/login", body, "", http.StatusOK)

	var response struct {
		Token string `json:"access_token"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Token == "" {
		t.Fatal("access token was not received")
	}

	return response.Token
}

func checkProfile(t *testing.T, role domain.Role) {
	t.Helper()

	// preparing
	router, mockUserRepo, _ := prepareRouter(t)
	token := loginForTest(t, router, string(role))

	// test
	rec := sendRequest(t, router, http.MethodGet,
		"/auth/me", "", token, http.StatusOK)

	// assert
	var user domain.User

	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}

	if user.Role != role {
		t.Errorf("expected role was %v, got %v", role, user.Role)
	}

	if !mockUserRepo.FindByIDFnIsCalled {
		t.Error("FindByID was not called")
	}
}

func checkRoleRoute(t *testing.T, role, path string, expectedCode int) {
	t.Helper()

	// preparing
	router, mockUserRepo, _ := prepareRouter(t)
	token := loginForTest(t, router, role)

	// test
	sendRequest(t, router, http.MethodGet, path, "", token, expectedCode)

	// assert
	if !mockUserRepo.FindByIDFnIsCalled {
		t.Error("FindByID was not called")
	}
}

func TestLoginStudentSuccess(t *testing.T) {
	// preparing
	router, mockUserRepo, _ := prepareRouter(t)

	// test
	loginForTest(t, router, "student")

	// assert
	if !mockUserRepo.FindByLoginFnIsCalled {
		t.Error("FindByLogin was not called")
	}
}

func TestLoginCommandantSuccess(t *testing.T) {
	// preparing
	router, mockUserRepo, _ := prepareRouter(t)

	// test
	loginForTest(t, router, "commandant")

	// assert
	if !mockUserRepo.FindByLoginFnIsCalled {
		t.Error("FindByLogin was not called")
	}
}

func TestProfileStudentSuccess(t *testing.T) {
	checkProfile(t, domain.RoleStudent)
}

func TestProfileCommandantSuccess(t *testing.T) {
	checkProfile(t, domain.RoleCommandant)
}

func TestStudentRouteForStudentSuccess(t *testing.T) {
	checkRoleRoute(t, "student", "/student/me", http.StatusOK)
}

func TestCommandantRouteForStudentForbidden(t *testing.T) {
	checkRoleRoute(t, "student", "/commandant/me", http.StatusForbidden)
}

func TestStudentRouteForCommandantForbidden(t *testing.T) {
	checkRoleRoute(t, "commandant", "/student/me", http.StatusForbidden)
}

func TestCommandantRouteForCommandantSuccess(t *testing.T) {
	checkRoleRoute(t, "commandant", "/commandant/me", http.StatusOK)
}

func TestLoginInvalidCredentials(t *testing.T) {
	// preparing
	router, mockUserRepo, _ := prepareRouter(t)

	invalidBody := `{"login":"student","password":"bad"}`
	unknownBody := `{"login":"unknown","password":"bad"}`

	// test
	invalid := sendRequest(t, router, http.MethodPost,
		"/auth/login", invalidBody, "", http.StatusUnauthorized)

	invalidCalled := mockUserRepo.FindByLoginFnIsCalled
	mockUserRepo.FindByLoginFnIsCalled = false

	unknown := sendRequest(t, router, http.MethodPost,
		"/auth/login", unknownBody, "", http.StatusUnauthorized)

	// assert
	if invalid.Body.String() != unknown.Body.String() {
		t.Error("responses must be equal")
	}

	if !invalidCalled || !mockUserRepo.FindByLoginFnIsCalled {
		t.Error("FindByLogin was not called for both requests")
	}
}

func TestProfileMissingToken(t *testing.T) {
	// preparing
	router, mockUserRepo, _ := prepareRouter(t)

	// test
	sendRequest(t, router, http.MethodGet,
		"/auth/me", "", "", http.StatusUnauthorized)

	// assert
	if mockUserRepo.FindByIDFnIsCalled {
		t.Error("FindByID was called")
	}
}

func TestProfileInvalidToken(t *testing.T) {
	// preparing
	router, mockUserRepo, _ := prepareRouter(t)

	// test
	sendRequest(t, router, http.MethodGet,
		"/auth/me", "", "invalid-jwt", http.StatusUnauthorized)

	// assert
	if mockUserRepo.FindByIDFnIsCalled {
		t.Error("FindByID was called")
	}
}

func TestProfileExpiredToken(t *testing.T) {
	// preparing
	router, mockUserRepo, secret := prepareRouter(t)

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"role": domain.RoleStudent,
		"iss":  "ticket-service",
		"sub":  "student",
		"exp":  time.Now().Add(-time.Minute).Unix(),
	}).SignedString(secret)

	if err != nil {
		t.Fatal(err)
	}

	// test
	sendRequest(t, router, http.MethodGet,
		"/auth/me", "", token, http.StatusUnauthorized)

	// assert
	if mockUserRepo.FindByIDFnIsCalled {
		t.Error("FindByID was called")
	}
}
