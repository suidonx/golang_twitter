package controller

import (
	"log/slog"
	"net/http"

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
