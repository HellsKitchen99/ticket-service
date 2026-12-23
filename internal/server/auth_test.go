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

func TestAuthRoutes(t *testing.T) {
	secret := bytes.Repeat([]byte{1}, 32)
	ctx := context.Background()
	users := authTestUsers{accounts: make(map[string]authTestAccount)}
	routerService := service.NewAuth(security.NewJWT(secret, time.Minute), users)
	for _, role := range []domain.Role{domain.RoleStudent, domain.RoleCommandant} {
		if err := routerService.SeedAccount(ctx, role, string(role)+"-test"); err != nil {
			t.Fatal(err)
		}
	}
	router := server.NewRouter(routerService)
	request := func(method, path, body, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, want, res.Body)
		}
		return res
	}

	for _, role := range []string{"student", "commandant"} {
		body := `{"login":"` + role + `","password":"` + role + `-test","role":"commandant"}`
		res := request(http.MethodPost, "/auth/login", body, "", http.StatusOK)
		var login struct {
			Token string `json:"access_token"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &login); err != nil || login.Token == "" {
			t.Fatal("login response did not contain an access token")
		}
		res = request(http.MethodGet, "/auth/me", "", login.Token, http.StatusOK)
		var user domain.User
		if err := json.Unmarshal(res.Body.Bytes(), &user); err != nil || user.Role != domain.Role(role) {
			t.Fatalf("unexpected profile: %s", res.Body)
		}
		for _, routeRole := range []string{"student", "commandant"} {
			want := http.StatusForbidden
			if routeRole == role {
				want = http.StatusOK
			}
			request(http.MethodGet, "/"+routeRole+"/me", "", login.Token, want)
		}
	}

	invalid := request(http.MethodPost, "/auth/login", `{"login":"student","password":"bad"}`, "", http.StatusUnauthorized)
	unknown := request(http.MethodPost, "/auth/login", `{"login":"unknown","password":"bad"}`, "", http.StatusUnauthorized)
	if invalid.Body.String() != unknown.Body.String() {
		t.Fatal("unknown login and wrong password must return the same response")
	}
	request(http.MethodGet, "/auth/me", "", "", http.StatusUnauthorized)
	request(http.MethodGet, "/auth/me", "", "invalid-jwt", http.StatusUnauthorized)
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"role": domain.RoleStudent, "iss": "ticket-service", "sub": "student", "exp": time.Now().Add(-time.Minute).Unix()}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	request(http.MethodGet, "/auth/me", "", expired, http.StatusUnauthorized)
}

type authTestAccount struct {
	user domain.User
	hash []byte
}

type authTestUsers struct {
	service.UserRepository
	accounts map[string]authTestAccount
}

func (r authTestUsers) Seed(_ context.Context, user domain.User, hash []byte) error {
	r.accounts[user.Login] = authTestAccount{user: user, hash: hash}
	return nil
}

func (r authTestUsers) FindByLogin(_ context.Context, login string) (domain.User, []byte, bool, error) {
	account, ok := r.accounts[login]
	return account.user, account.hash, ok, nil
}

func (r authTestUsers) FindByID(_ context.Context, id string) (domain.User, bool, error) {
	for _, account := range r.accounts {
		if account.user.ID == id {
			return account.user, true, nil
		}
	}
	return domain.User{}, false, nil
}
