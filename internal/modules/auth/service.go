package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/pratyoos/primestay-backend/internal/platform/database/db"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrEmailTaken   = errors.New("email already registered")
)

type Service struct {
	queries *db.Queries
}

func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (db.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	fullName := strings.TrimSpace(input.FullName)

	if !strings.Contains(email, "@") || fullName == "" {
		return db.User{}, ErrInvalidInput
	}
	if len(input.Password) < 8 || len(input.Password) > 72 {
		return db.User{}, ErrInvalidInput
	}

	hash, err := HashPassword(input.Password)
	if err != nil {
		return db.User{}, err
	}

	user, err := s.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return db.User{}, ErrEmailTaken
		}
		return db.User{}, err
	}

	return user, nil
}
