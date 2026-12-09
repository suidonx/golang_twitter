package service

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	repository "github.com/suidonx/golang_twitter/internal/repository/sqlc"
)

type TweetService struct {
	queries *repository.Queries
	db      *sql.DB
}

func NewTweetService(q *repository.Queries, db *sql.DB) *TweetService {
	return &TweetService{queries: q, db: db}
}

func (ts *TweetService) Post(ctx context.Context, content string, userID uuid.UUID) error {
	postParmas := repository.CreatePostParams{
		Content: content,
		UserID:  userID,
	}

	err := ts.queries.CreatePost(ctx, postParmas)
	if err != nil {
		return err
	}

	return nil
}

func (ts *TweetService) List(ctx context.Context, limit, offset int32) ([]repository.ListPostsRow, error) {
	listPostsParam := repository.ListPostsParams{Limit: limit, Offset: offset}
	posts, err := ts.queries.ListPosts(ctx, listPostsParam)
	if err != nil {
		return nil, err
	}

	return posts, nil
}

func (ts *TweetService) Show(ctx context.Context, postID uuid.UUID) (repository.GetPostByIDRow, error) {
	post, err := ts.queries.GetPostByID(ctx, postID)
	if err != nil {
		return repository.GetPostByIDRow{}, err
	}

	return post, nil
}

func (ts *TweetService) Like(ctx context.Context, userID, postID uuid.UUID) (bool, error) {
	likePostParam := repository.LikePostParams{
		UserID: userID,
		PostID: postID,
	}
	rowsAffected, err := ts.queries.LikePost(ctx, likePostParam)
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

func (ts *TweetService) Unlike(ctx context.Context, userID, postID uuid.UUID) error {
	unlikePostParam := repository.UnlikePostParams{
		UserID: userID,
		PostID: postID,
	}
	err := ts.queries.UnlikePost(ctx, unlikePostParam)
	if err != nil {
		return err
	}

	return nil
}

func (ts *TweetService) Retweet(ctx context.Context, userID, postID uuid.UUID) (bool, error) {
	retweetPostParam := repository.RetweetPostParams{
		UserID: userID,
		PostID: postID,
	}
	rowsAffected, err := ts.queries.RetweetPost(ctx, retweetPostParam)
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

func (ts *TweetService) Unretweet(ctx context.Context, userID, postID uuid.UUID) error {
	unretweetPostParam := repository.UnretweetPostParams{
		UserID: userID,
		PostID: postID,
	}
	err := ts.queries.UnretweetPost(ctx, unretweetPostParam)
	if err != nil {
		return err
	}

	return nil
}

func (ts *TweetService) Bookmark(ctx context.Context, userID, postID uuid.UUID) (bool, error) {
	bookmarkParams := repository.BookmarkTweetParams{
		UserID: userID,
		PostID: postID,
	}
	rowsAffected, err := ts.queries.BookmarkTweet(ctx, bookmarkParams)
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil

}

func (ts *TweetService) Unbookmark(ctx context.Context, userID, postID uuid.UUID) error {
	unbookmarkParams := repository.UnbookmarkTweetParams{
		UserID: userID,
		PostID: postID,
	}
	err := ts.queries.UnbookmarkTweet(ctx, unbookmarkParams)
	if err != nil {
		return err
	}

	return nil
}

func (ts *TweetService) ListBookmarks(ctx context.Context, userID uuid.UUID) ([]repository.Post, error) {
	posts, err := ts.queries.ListBookmarks(ctx, userID)
	if err != nil {
		return []repository.Post{}, err
	}
	return posts, nil
}
