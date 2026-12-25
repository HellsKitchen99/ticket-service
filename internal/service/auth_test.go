package service

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/security"
	"golang.org/x/crypto/bcrypt"
)

type MockUserRepository struct {
	UserRepository

	CreateStudentFn         func(context.Context, string, []byte) (bool, error)
	CreateStudentFnIsCalled bool
	FindByLoginFn           func(context.Context, string) (domain.User, []byte, bool, error)
	FindByLoginFnIsCalled   bool
	FindByIDFn              func(context.Context, string) (domain.User, bool, error)
	FindByIDFnIsCalled      bool
}

func (m *MockUserRepository) CreateStudent(ctx context.Context, login string, hash []byte) (bool, error) {
	m.CreateStudentFnIsCalled = true

	if m.CreateStudentFn != nil {
		return m.CreateStudentFn(ctx, login, hash)
	}

	return false, nil
}

func (m *MockUserRepository) FindByLogin(ctx context.Context, login string) (domain.User, []byte, bool, error) {
	m.FindByLoginFnIsCalled = true
	return m.FindByLoginFn(ctx, login)
}

func (m *MockUserRepository) FindByID(ctx context.Context, id string) (domain.User, bool, error) {
	m.FindByIDFnIsCalled = true
	return m.FindByIDFn(ctx, id)
}

const testPassword = "test-student-password"

func prepareAuth(repo UserRepository) *Auth {
	secret := bytes.Repeat([]byte{1}, 32)
	return NewAuth(security.NewJWT(secret, time.Minute), repo)
}

func TestRegisterReservedLogin(t *testing.T) {
	// preparing
	mockUserRepo := &MockUserRepository{}
	auth := prepareAuth(mockUserRepo)
	expectedError := ErrLoginTaken

	// test
	err := auth.Register(context.Background(),
		"commandant", testPassword, testPassword)

	// assert
	if !errors.Is(err, expectedError) {
		t.Errorf("expected error was %v, got %v", expectedError, err)
	}

	if mockUserRepo.CreateStudentFnIsCalled {
		t.Error("CreateStudent was called")
	}
}

func TestRegisterInvalidConfirmation(t *testing.T) {
	// preparing
	mockUserRepo := &MockUserRepository{}
	auth := prepareAuth(mockUserRepo)
	expectedError := ErrInvalidRegistration

	// test
	err := auth.Register(context.Background(),
		"NewStudent", testPassword, "different-password")

	// assert
	if !errors.Is(err, expectedError) {
		t.Errorf("expected error was %v, got %v", expectedError, err)
	}

	if mockUserRepo.CreateStudentFnIsCalled {
		t.Error("CreateStudent was called")
	}
}

func TestRegisterSuccess(t *testing.T) {
	// preparing
	var actualLogin string
	var actualHash []byte

	mockUserRepo := &MockUserRepository{
		CreateStudentFn: func(ctx context.Context, login string, hash []byte) (bool, error) {
			actualLogin = login
			actualHash = hash
			return true, nil
		},
	}

	auth := prepareAuth(mockUserRepo)
	expectedLogin := "newstudent"

	// test
	err := auth.Register(context.Background(),
		" NewStudent ", testPassword, testPassword)

	// assert
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	if !mockUserRepo.CreateStudentFnIsCalled {
		t.Error("CreateStudent was not called")
	}

	if actualLogin != expectedLogin {
		t.Errorf("expected login was %v, got %v", expectedLogin, actualLogin)
	}

	if bcrypt.CompareHashAndPassword(actualHash, []byte(testPassword)) != nil {
		t.Error("password was not hashed correctly")
	}
}

func TestRegisterDuplicateLogin(t *testing.T) {
	// preparing
	mockUserRepo := &MockUserRepository{
		CreateStudentFn: func(ctx context.Context, login string, hash []byte) (bool, error) {
			return false, nil
		},
	}

	auth := prepareAuth(mockUserRepo)
	expectedError := ErrLoginTaken

	// test
	err := auth.Register(context.Background(),
		"newstudent", testPassword, testPassword)

	// assert
	if !errors.Is(err, expectedError) {
		t.Errorf("expected error was %v, got %v", expectedError, err)
	}

	if !mockUserRepo.CreateStudentFnIsCalled {
		t.Error("CreateStudent was not called")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	// preparing
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}

	mockUser := domain.User{
		ID:    "test-student-id",
		Login: "newstudent",
		Role:  domain.RoleStudent,
	}

	mockUserRepo := &MockUserRepository{
		FindByLoginFn: func(ctx context.Context, login string) (domain.User, []byte, bool, error) {
			return mockUser, hash, login == mockUser.Login, nil
		},
	}

	auth := prepareAuth(mockUserRepo)
	expectedError := ErrInvalidCredentials

	// test
	_, _, err = auth.Login(context.Background(),
		"newstudent", "wrong-password")

	// assert
	if !errors.Is(err, expectedError) {
		t.Errorf("expected error was %v, got %v", expectedError, err)
	}

	if !mockUserRepo.FindByLoginFnIsCalled {
		t.Error("FindByLogin was not called")
	}
}

func TestLoginAndAuthenticateSuccess(t *testing.T) {
	// preparing
	var registeredUser domain.User
	var registeredHash []byte

	expectedUser := domain.User{
		ID:    "test-student-id",
		Login: "newstudent",
		Role:  domain.RoleStudent,
	}

	mockUserRepo := &MockUserRepository{
		CreateStudentFn: func(ctx context.Context, login string, hash []byte) (bool, error) {
			registeredUser = domain.User{
				ID:    expectedUser.ID,
				Login: login,
				Role:  domain.RoleStudent,
			}
			registeredHash = hash
			return true, nil
		},
		FindByLoginFn: func(ctx context.Context, login string) (domain.User, []byte, bool, error) {
			return registeredUser, registeredHash, login == registeredUser.Login, nil
		},
		FindByIDFn: func(ctx context.Context, id string) (domain.User, bool, error) {
			return registeredUser, id == registeredUser.ID, nil
		},
	}

	auth := prepareAuth(mockUserRepo)
	ctx := context.Background()

	if err := auth.Register(ctx, " NewStudent ", testPassword, testPassword); err != nil {
		t.Fatal(err)
	}

	// test
	token, _, err := auth.Login(ctx, "NewStudent", testPassword)
	if err != nil {
		t.Fatal(err)
	}

	user, authenticated, err := auth.Authenticate(ctx, token)

	// assert
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	if !authenticated {
		t.Error("user was not authenticated")
	}

	if user != expectedUser {
		t.Errorf("expected user was %+v, got %+v", expectedUser, user)
	}

	if !mockUserRepo.CreateStudentFnIsCalled {
		t.Error("CreateStudent was not called")
	}

	if !mockUserRepo.FindByLoginFnIsCalled {
		t.Error("FindByLogin was not called")
	}

	if !mockUserRepo.FindByIDFnIsCalled {
		t.Error("FindByID was not called")
	}
}
