package service

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	repository "github.com/suidonx/golang_twitter/internal/repository/sqlc"
)

type UserService struct {
	queries *repository.Queries
	db      *sql.DB
}

func NewUserService(q *repository.Queries, db *sql.DB) *UserService {
	return &UserService{queries: q, db: db}
}

func (us *UserService) Show(ctx context.Context, userID uuid.UUID) (repository.User, error) {
	user, err := us.queries.GetUser(ctx, userID)
	if err != nil {
		return repository.User{}, err
	}
	return user, nil
}
