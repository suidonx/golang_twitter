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

func (us *UserService) ListRetweet(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]repository.Post, error) {
	listRetweetParam := repository.ListRetweetParams{UserID: userID, Limit: limit, Offset: offset}
	retweets, err := us.queries.ListRetweet(ctx, listRetweetParam)
	if err != nil {
		return nil, err
	}
	return retweets, nil
}

func (us *UserService) FollowUser(ctx context.Context, followerID uuid.UUID, followeeID uuid.UUID) (bool, error) {
	followUserParams := repository.FollowUserParams{FollowerID: followerID, FolloweeID: followeeID}
	rowsAffected, err := us.queries.FollowUser(ctx, followUserParams)
	if err != nil {
		return false, err
	}
	return rowsAffected > 0, nil
}

func (us *UserService) UnfollowUser(ctx context.Context, followerID uuid.UUID, followeeID uuid.UUID) error {
	unfollowUserParams := repository.UnfollowUserParams{FollowerID: followerID, FolloweeID: followeeID}
	err := us.queries.UnfollowUser(ctx, unfollowUserParams)
	if err != nil {
		return err
	}
	return nil
}

func (us *UserService) ListFollowing(ctx context.Context, followerID uuid.UUID, limit, offset int32) ([]repository.User, error) {
	listFollowingParams := repository.ListFollowingParams{FollowerID: followerID, Limit: limit, Offset: offset}
	follows, err := us.queries.ListFollowing(ctx, listFollowingParams)
	if err != nil {
		return []repository.User{}, err
	}
	return follows, nil
}

func (us *UserService) ListFollower(ctx context.Context, followeeID uuid.UUID, limit, offset int32) ([]repository.User, error) {
	listFollowerParams := repository.ListFollowerParams{FolloweeID: followeeID, Limit: limit, Offset: offset}
	follows, err := us.queries.ListFollower(ctx, listFollowerParams)
	if err != nil {
		return []repository.User{}, err
	}
	return follows, nil
}

func (us *UserService) DeleteMe(ctx context.Context, userID uuid.UUID) error {
	err := us.DeleteMe(ctx, userID)
	if err != nil {
		return err
	}
	return nil
}
