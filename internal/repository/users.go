package repository

import (
	"context"
	"errors"

	"github.com/HellsKitchen99/ticket-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Users struct {
	db *pgxpool.Pool
}

func NewUsers(db *pgxpool.Pool) *Users {
	return &Users{db: db}
}

func (r *Users) CreateStudent(ctx context.Context, login string, hash []byte) (bool, error) {
	result, err := r.db.Exec(ctx, `
		INSERT INTO users (login, password_hash, role)
		VALUES ($1, $2, 'student')
		ON CONFLICT (login) DO NOTHING
	`, login, string(hash))
	return result.RowsAffected() == 1, err
}

func (r *Users) Seed(ctx context.Context, user domain.User, hash []byte) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO users (id, login, password_hash, role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO NOTHING
	`, user.ID, user.Login, string(hash), user.Role)
	return err
}

func (r *Users) FindByLogin(ctx context.Context, login string) (domain.User, []byte, bool, error) {
	var user domain.User
	var hash string
	err := r.db.QueryRow(ctx, `
		SELECT id, login, role, password_hash FROM users WHERE login = $1
	`, login).Scan(&user.ID, &user.Login, &user.Role, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, nil, false, nil
	}
	return user, []byte(hash), err == nil, err
}

func (r *Users) FindByID(ctx context.Context, id string) (domain.User, bool, error) {
	var user domain.User
	err := r.db.QueryRow(ctx, `
		SELECT id, login, role FROM users WHERE id = $1
	`, id).Scan(&user.ID, &user.Login, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, false, nil
	}
	return user, err == nil, err
}
