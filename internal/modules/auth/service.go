package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/pratyoos/primestay-backend/internal/platform/database/db"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserDisabled       = errors.New("user is disabled")
)

const (
	minPasswordLen = 8
	maxPasswordLen = 72 // bcrypt ignores bytes past 72

	statusActive = "active"

	pgUniqueViolation = "23505"
)

var dummyHash = sync.OnceValue(func() string {
	hash, _ := HashPassword("dummy-password-for-timing")
	return hash
})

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
	email := normalizeEmail(input.Email)
	fullName := strings.TrimSpace(input.FullName)

	if err := validateRegistration(email, input.Password, fullName); err != nil {
		return db.User{}, err
	}

	hash, err := HashPassword(input.Password)
	if err != nil {
		return db.User{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return db.User{}, ErrEmailTaken
		}
		return db.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

type LoginInput struct {
	Email    string
	Password string
}

func (s *Service) Login(ctx context.Context, input LoginInput) (db.User, error) {
	user, err := s.queries.GetUserByEmail(ctx, normalizeEmail(input.Email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			CheckPasswordHash(input.Password, dummyHash())
			return db.User{}, ErrInvalidCredentials
		}
		return db.User{}, fmt.Errorf("get user by email: %w", err)
	}

	if !CheckPasswordHash(input.Password, user.PasswordHash) {
		return db.User{}, ErrInvalidCredentials
	}

	if user.Status != statusActive {
		return db.User{}, ErrUserDisabled
	}

	return user, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateRegistration(email, password, fullName string) error {
	if !strings.Contains(email, "@") || fullName == "" {
		return ErrInvalidInput
	}
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return ErrInvalidInput
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation
}
