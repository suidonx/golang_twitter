package controller

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/suidonx/golang_twitter/internal/service"
)

type UserController struct {
	userService *service.UserService
}

func NewUsertController(t *service.UserService) *UserController {
	return &UserController{userService: t}
}

func (uc *UserController) Show(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userID"})
		return
	}

	user, err := uc.userService.Show(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		slog.Error(err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": user})
	return
}

func (uc *UserController) ListRetweet(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer"})
		return
	}

	limit := 20
	offset := (page - 1) * 20

	userID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userID"})
		return
	}

	retweets, err := uc.userService.ListRetweet(c.Request.Context(), userID, int32(limit+1), int32(offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	has_next := len(retweets) > limit

	if has_next {
		retweets = retweets[:limit]
	}

	c.JSON(http.StatusOK, gin.H{
		"data": retweets,
		"meta": gin.H{
			"page":     page,
			"has_next": has_next,
		},
	})
	return
}

func (uc *UserController) FollowUser(c *gin.Context) {
	followeeID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userID"})
		return
	}

	session := sessions.Default(c)

	followerID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	created, err := uc.userService.FollowUser(c.Request.Context(), followerID, followeeID)
	if created {
		c.JSON(http.StatusCreated, gin.H{"message": "followed!"})
		return
	} else {
		c.JSON(http.StatusNoContent, gin.H{"error": "internal server error"})
		return
	}
}

func (uc *UserController) UnfollowUser(c *gin.Context) {
	followeeID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	session := sessions.Default(c)

	followerID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	err = uc.userService.UnfollowUser(c.Request.Context(), followerID, followeeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		slog.Error(err.Error())
		return
	}

	c.Status(http.StatusNoContent)
	return
}

func (uc *UserController) ListFollowing(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer"})
		return
	}

	limit := 20
	offset := (page - 1) * 20

	followerID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userID"})
		return
	}

	follows, err := uc.userService.ListFollowing(c.Request.Context(), followerID, int32(limit+1), int32(offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	has_next := len(follows) > limit

	if has_next {
		follows = follows[:limit]
	}

	c.JSON(http.StatusOK, gin.H{
		"data": follows,
		"meta": gin.H{
			"page":     page,
			"has_next": has_next,
		},
	})
	return
}

func (uc *UserController) ListFollower(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer"})
		return
	}

	limit := 20
	offset := (page - 1) * 20

	followeeID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userID"})
		return
	}

	follows, err := uc.userService.ListFollower(c.Request.Context(), followeeID, int32(limit+1), int32(offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	has_next := len(follows) > limit

	if has_next {
		follows = follows[:limit]
	}

	c.JSON(http.StatusOK, gin.H{
		"data": follows,
		"meta": gin.H{
			"page":     page,
			"has_next": has_next,
		},
	})
	return
}

func (uc *UserController) DeleteMe(c *gin.Context) {
	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	err := uc.userService.DeleteMe(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.Status(http.StatusNoContent)
	return
}
