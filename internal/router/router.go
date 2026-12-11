package router

import (
	"encoding/gob"
	"log"
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/suidonx/golang_twitter/internal/controller"
)

func Setup(ac *controller.AuthController, tc *controller.TweetController, uc *controller.UserController, gc *controller.GroupController) *gin.Engine {
	router := gin.Default()

	sessionSecret := os.Getenv("SESSION_SECRET")
	if sessionSecret == "" {
		log.Fatal("SESSION_SECRETが設定されていません")
	}

	gob.Register(uuid.UUID{})
	store, err := redis.NewStore(10, "tcp", "redis:6379", "", "", []byte(sessionSecret))
	if err != nil {
		panic(err)
	}
	store.Options(sessions.Options{
		Path:     "/", // サイト全体のリクエストでセッションCookieを使用できる
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   true,
	})
	router.Use(sessions.Sessions("session_id", store)) // Cookie名がsession_id

	router.GET("/health_check", controller.HealthCheck)
	router.GET("/activate", ac.Activate)

	router.POST("/signup", ac.SignUp)
	router.POST("/login", ac.Login)

	router.GET("/posts", tc.List)
	router.GET("/posts/:postID", tc.Show)
	router.POST("/post", tc.POST)
	router.PUT("/posts/:postID/like/", tc.Like)
	router.DELETE("/posts/:postID/like/", tc.Unlike)
	router.PUT("/posts/:postID/retweet/", tc.Retweet)
	router.DELETE("/posts/:postID/retweet/", tc.Unretweet)
	router.PUT("/posts/:postID/bookmark/", tc.BookmarkTweet)
	router.DELETE("/posts/:postID/bookmark/", tc.UnbookmarkTweet)

	router.GET("/users/:userID", uc.Show)
	router.GET("/users/:userID/retweets/", uc.ListRetweet)
	router.GET("/users/:userID/following/", uc.ListFollowing)
	router.GET("/users/:userID/followers/", uc.ListFollower)
	router.PUT("/users/:userID/follow/", uc.FollowUser)
	router.DELETE("/users/:userID/follow/", uc.UnfollowUser)
	router.DELETE("/users/me", uc.DeleteMe)

	router.GET("/groups", gc.ListGroup)
	router.POST("/groups", gc.CreateGroup)
	router.POST("/groups/:groupID/message", gc.CreateMessage)
	router.PUT("/groups/:groupID/membership/:userID", gc.JoinGroup)
	router.DELETE("/groups/:groupID/membership/:userID", gc.LeaveGroup)

	router.GET("/messages/", gc.ListMessage)
	router.GET("/bookmarks/", tc.ListBookmarks)

	return router
}
