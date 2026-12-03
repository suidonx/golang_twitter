package service

import (
	"database/sql"

	repository "github.com/suidonx/golang_twitter/internal/repository/sqlc"
)

type UserService struct {
	queries *repository.Queries
	db      *sql.DB
}

func NewUserService(q *repository.Queries, db *sql.DB) *UserService {
	return &UserService{queries: q, db: db}
}
