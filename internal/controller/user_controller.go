package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/suidonx/golang_twitter/internal/service"
)

type UserController struct {
	userService *service.UserService
}

func NewUsertController(t *service.UserService) *UserController {
	return &UserController{userService: t}
}

func (uc *UserController) Show(c *gin.Context) {

}
