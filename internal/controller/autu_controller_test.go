package controller

import (
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/suidonx/golang_twitter/internal/validation"
)

func TestSignUp(t *testing.T) {
	if err := validation.Register(); err != nil {
		log.Fatal(err)
	}

	router := gin.New()
	ac := NewAuthController(nil)
	router.POST("/signup", ac.SignUp)

	tests := []struct {
		name     string
		body     string
		wantCode int
	}{
		{
			name:     "invalid email",
			body:     `{"email":"invalid","password":"Test123!"}`,
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "invalid json",
			body:     `{"email":`,
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			w := httptest.NewRecorder()
			req := httptest.NewRequest(
				http.MethodPost,
				"/signup",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			// Act
			router.ServeHTTP(w, req)

			// Assert
			if w.Code != tt.wantCode {
				t.Errorf("status code: got %d, want %d",
					w.Code, tt.wantCode)
			}
		})
	}
}
