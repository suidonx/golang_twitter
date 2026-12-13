package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/suidonx/golang_twitter/config"
	"github.com/suidonx/golang_twitter/internal/controller"
	repository "github.com/suidonx/golang_twitter/internal/repository/sqlc"
	"github.com/suidonx/golang_twitter/internal/router"
	"github.com/suidonx/golang_twitter/internal/service"
	"github.com/suidonx/golang_twitter/internal/validation"
)

func main() {
	if err := validation.Register(); err != nil {
		log.Fatal(err)
	}

	cfg := config.Load()
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
	)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err) // エラーを記録して終了する
	}
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	queries := repository.New(db)
	authService := service.NewAuthService(queries, db)
	authController := controller.NewAuthController(authService)
	tweetService := service.NewTweetService(queries, db)
	tweetController := controller.NewTweetController(tweetService)
	userService := service.NewUserService(queries, db)
	userController := controller.NewUsertController(userService)
	groupService := service.NewGroupService(queries, db)
	groupController := controller.NewGroupController(groupService)
	r := router.Setup(authController, tweetController, userController, groupController)

	r.Run(":8080")
}
