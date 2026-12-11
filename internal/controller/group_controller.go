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

type GroupController struct {
	groupService *service.GroupService
}

type createGroupRequest struct {
	GroupName string `json:"name" binding:"required"`
}

func NewGroupController(groupService *service.GroupService) *GroupController {
	return &GroupController{groupService: groupService}
}

func (gc *GroupController) CreateGroup(c *gin.Context) {
	var req createGroupRequest
	err := c.ShouldBind(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	err = gc.groupService.CreateGroup(c.Request.Context(), req.GroupName, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "created group"})
	return
}

func (gc *GroupController) ListGroup(c *gin.Context) {
	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	groups, err := gc.groupService.ListGroup(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": groups})
	return
}

type createMessageRequest struct {
	Content string `json:"content" binding:"required"`
}

func (gc *GroupController) CreateMessage(c *gin.Context) {
	var req createMessageRequest
	c.ShouldBind(&req)

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	groupID, err := uuid.Parse(c.Param("groupID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid groupID"})
		return
	}

	err = gc.groupService.CreateMessage(c.Request.Context(), req.Content, userID, groupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "message created!"})
	return
}

func (gc *GroupController) ListMessage(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer"})
		return
	}

	limit := 20
	offset := (page - 1) * 20

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	messages, err := gc.groupService.ListMessage(c.Request.Context(), userID, int32(limit+1), int32(offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		slog.Error(err.Error())
		return
	}

	has_next := len(messages) > limit

	if has_next {
		messages = messages[:limit]
	}

	c.JSON(http.StatusOK, gin.H{
		"data": messages,
		"meta": gin.H{
			"page":     page,
			"has_next": has_next,
		},
	})
	return
}

func (gc *GroupController) JoinGroup(c *gin.Context) {
	groupID, err := uuid.Parse(c.Param("groupID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group ID"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	created, err := gc.groupService.JoinGroup(c.Request.Context(), userID, groupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		return
	}

	if created {
		c.JSON(http.StatusCreated, gin.H{"message": "group joined"})
	} else {
		c.Status(http.StatusNoContent)
	}
	return
}

func (gc *GroupController) LeaveGroup(c *gin.Context) {
	groupID, err := uuid.Parse(c.Param("groupID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group ID"})
		return
	}

	session := sessions.Default(c)

	userID, ok := session.Get("user_id").(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	err = gc.groupService.LeaveGroup(c.Request.Context(), userID, groupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server error"})
		slog.Error(err.Error())
		return
	}

	c.Status(http.StatusNoContent)
	return
}
