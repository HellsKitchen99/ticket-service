package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/HellsKitchen99/ticket-service/internal/security"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type account struct {
	user domain.User
	hash []byte
}

type Auth struct {
	tokens   *security.JWT
	accounts map[string]account
}

func NewAuth(tokens *security.JWT, studentPassword, commandantPassword string) (*Auth, error) {
	s := &Auth{tokens: tokens, accounts: make(map[string]account, 2)}
	for role, password := range map[domain.Role]string{
		domain.RoleStudent: studentPassword, domain.RoleCommandant: commandantPassword,
	} {
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("hash %s bootstrap password: %w", role, err)
		}
		login := string(role)
		s.accounts[login] = account{user: domain.User{ID: login, Login: login, Role: role}, hash: hash}
	}
	return s, nil
}

func (s *Auth) Login(login, password string) (string, time.Time, error) {
	entry, exists := s.accounts[login]
	hash := entry.hash
	if !exists {
		hash = s.accounts[string(domain.RoleStudent)].hash
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte(password)); err != nil || !exists {
		return "", time.Time{}, ErrInvalidCredentials
	}
	return s.tokens.Issue(entry.user)
}

func (s *Auth) Authenticate(token string) (domain.User, bool) {
	subject, role, err := s.tokens.Verify(token)
	entry, exists := s.accounts[subject]
	if err != nil || !exists || entry.user.Role != role {
		return domain.User{}, false
	}
	return entry.user, true
}
