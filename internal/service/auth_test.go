package service

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/security"
)

type testUsers struct {
	UserRepository
	user domain.User
	hash []byte
}

func (r *testUsers) CreateStudent(_ context.Context, login string, hash []byte) (bool, error) {
	if r.user.Login == login {
		return false, nil
	}
	r.user = domain.User{ID: "test-student-id", Login: login, Role: domain.RoleStudent}
	r.hash = hash
	return true, nil
}

func (r *testUsers) FindByLogin(_ context.Context, login string) (domain.User, []byte, bool, error) {
	return r.user, r.hash, login == r.user.Login, nil
}

func (r *testUsers) FindByID(_ context.Context, id string) (domain.User, bool, error) {
	return r.user, id == r.user.ID, nil
}

func TestRegisterAndLoginStudent(t *testing.T) {
	ctx := context.Background()
	repo := &testUsers{}
	auth := NewAuth(security.NewJWT(bytes.Repeat([]byte{1}, 32), time.Minute), repo)
	const password = "test-student-password"

	if err := auth.Register(ctx, "commandant", password, password); !errors.Is(err, ErrLoginTaken) {
		t.Fatalf("reserved login error = %v", err)
	}
	if err := auth.Register(ctx, "NewStudent", password, "different-password"); !errors.Is(err, ErrInvalidRegistration) {
		t.Fatalf("confirmation error = %v", err)
	}
	if err := auth.Register(ctx, " NewStudent ", password, password); err != nil {
		t.Fatal(err)
	}
	if repo.user.Login != "newstudent" || repo.user.Role != domain.RoleStudent || string(repo.hash) == password {
		t.Fatal("account must have a normalized login, student role, and hashed password")
	}
	if err := auth.Register(ctx, "newstudent", password, password); !errors.Is(err, ErrLoginTaken) {
		t.Fatalf("duplicate login error = %v", err)
	}
	if _, _, err := auth.Login(ctx, "newstudent", "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v", err)
	}

	token, _, err := auth.Login(ctx, "NewStudent", password)
	if err != nil {
		t.Fatal(err)
	}
	user, authenticated, err := auth.Authenticate(ctx, token)
	if err != nil || !authenticated || user != repo.user {
		t.Fatalf("authentication failed: user=%+v, authenticated=%t, error=%v", user, authenticated, err)
	}
}
