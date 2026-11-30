package security

import (
	"time"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

const issuer = "ticket-service"

type claims struct {
	Role domain.Role `json:"role"`
	jwt.RegisteredClaims
}

type JWT struct {
	secret []byte
	ttl    time.Duration
}

func NewJWT(secret []byte, ttl time.Duration) *JWT {
	return &JWT{secret: secret, ttl: ttl}
}

func (s *JWT) Issue(user domain.User) (string, time.Time, error) {
	now := time.Now()
	expiry := jwt.NewNumericDate(now.Add(s.ttl))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Role: user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: issuer, Subject: user.ID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: expiry,
		},
	})
	signed, err := token.SignedString(s.secret)
	return signed, expiry.Time, err
}

func (s *JWT) Verify(token string) (string, domain.Role, error) {
	var identity claims
	_, err := jwt.ParseWithClaims(token, &identity, func(*jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(), jwt.WithIssuer(issuer), jwt.WithIssuedAt())
	return identity.Subject, identity.Role, err
}
