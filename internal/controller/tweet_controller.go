package controller

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/suidonx/golang_twitter/internal/service"
)

type TweetController struct {
	tweetService *service.TweetService
}

func NewTweetController(t *service.TweetService) *TweetController {
	return &TweetController{tweetService: t}
}

type PostRequest struct {
	Content string `json:"content" binding:"required,max=140,min=1"`
}

func (tc *TweetController) POST(c *gin.Context) {
	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	err := tc.tweetService.Post(c.Request.Context(), req.Content, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user_id": userID, "content": req.Content})
	return
}

func (tc *TweetController) List(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer"})
		return
	}

	limit := 20
	offset := (page - 1) * 20

	posts, err := tc.tweetService.List(c.Request.Context(), int32(limit+1), int32(offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	has_next := len(posts) > limit

	if has_next {
		posts = posts[:limit]
	}

	c.JSON(http.StatusOK, gin.H{
		"data": posts,
		"meta": gin.H{
			"page":     page,
			"has_next": has_next,
		},
	})
	return
}

func (tc *TweetController) Show(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	post, err := tc.tweetService.Show(c.Request.Context(), postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return

	}

	c.JSON(http.StatusOK, gin.H{
		"data": post,
	})
	return

}

func (tc *TweetController) Like(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	created, err := tc.tweetService.Like(c.Request.Context(), userID, postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}

	if created {
		c.JSON(http.StatusCreated, gin.H{"message": "post liked"})
	} else {
		c.Status(http.StatusNoContent)
	}
	return
}

func (tc *TweetController) Unlike(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	err = tc.tweetService.Unlike(c.Request.Context(), userID, postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		slog.Error(err.Error())
		return
	}

	c.Status(http.StatusNoContent)
	return
}

func (tc *TweetController) Retweet(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	created, err := tc.tweetService.Retweet(c.Request.Context(), userID, postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}

	if created {
		c.JSON(http.StatusCreated, gin.H{"message": "post retweeted"})
	} else {
		c.Status(http.StatusNoContent)
	}
	return
}
func (tc *TweetController) Unretweet(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	err = tc.tweetService.Unretweet(c.Request.Context(), userID, postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		slog.Error(err.Error())
		return
	}

	c.Status(http.StatusNoContent)
	return
}

func (tc *TweetController) BookmarkTweet(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	created, err := tc.tweetService.Bookmark(c.Request.Context(), userID, postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}

	if created {
		c.JSON(http.StatusCreated, gin.H{"message": "post bookmarked"})
	} else {
		c.Status(http.StatusNoContent)
	}
	return
}

func (tc *TweetController) UnbookmarkTweet(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("postID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post ID"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	err = tc.tweetService.Unbookmark(c.Request.Context(), userID, postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		slog.Error(err.Error())
		return
	}

	c.Status(http.StatusNoContent)
	return
}

func (tc *TweetController) ListBookmarks(c *gin.Context) {
	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	posts, err := tc.tweetService.ListBookmarks(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		slog.Error(err.Error())
		return
	}

	c.JSON(http.StatusOK, posts)
	return
}
