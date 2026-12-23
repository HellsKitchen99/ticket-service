package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/security"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidRegistration = errors.New("invalid registration")
	ErrLoginTaken          = errors.New("login already taken")
	loginPattern           = regexp.MustCompile(`^[a-z0-9_-]{3,32}$`)
)

type UserRepository interface {
	CreateStudent(context.Context, string, []byte) (bool, error)
	Seed(context.Context, domain.User, []byte) error
	FindByLogin(context.Context, string) (domain.User, []byte, bool, error)
	FindByID(context.Context, string) (domain.User, bool, error)
}

type Auth struct {
	tokens *security.JWT
	users  UserRepository
}

func NewAuth(tokens *security.JWT, users UserRepository) *Auth {
	return &Auth{tokens: tokens, users: users}
}

func (s *Auth) SeedAccount(ctx context.Context, role domain.Role, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	login := string(role)
	return s.users.Seed(ctx, domain.User{ID: login, Login: login, Role: role}, hash)
}

func (s *Auth) Register(ctx context.Context, login, password, confirmation string) error {
	login = strings.ToLower(strings.TrimSpace(login))
	if !loginPattern.MatchString(login) || utf8.RuneCountInString(password) < 8 ||
		len(password) > 72 || password != confirmation {
		return ErrInvalidRegistration
	}
	if login == string(domain.RoleStudent) || login == string(domain.RoleCommandant) {
		return ErrLoginTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	created, err := s.users.CreateStudent(ctx, login, hash)
	if err != nil {
		return err
	}
	if !created {
		return ErrLoginTaken
	}
	return nil
}

func (s *Auth) Login(ctx context.Context, login, password string) (string, time.Time, error) {
	user, hash, found, err := s.users.FindByLogin(ctx, strings.ToLower(strings.TrimSpace(login)))
	if err != nil {
		return "", time.Time{}, err
	}
	if !found || bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return "", time.Time{}, ErrInvalidCredentials
	}
	return s.tokens.Issue(user)
}

func (s *Auth) Authenticate(ctx context.Context, token string) (domain.User, bool, error) {
	subject, role, err := s.tokens.Verify(token)
	if err != nil {
		return domain.User{}, false, nil
	}
	user, found, err := s.users.FindByID(ctx, subject)
	if err != nil || !found || user.Role != role {
		return domain.User{}, false, err
	}
	return user, true, nil
}
