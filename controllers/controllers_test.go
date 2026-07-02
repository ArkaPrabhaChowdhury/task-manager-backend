package controllers_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"task-manager-backend/controllers"
	"task-manager-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/api/auth/signup", controllers.Signup)
	r.POST("/api/auth/login", controllers.Login)
	r.POST("/api/tasks", func(c *gin.Context) {
		c.Set("userID", uint(1))
		c.Set("userRole", "user")
		controllers.CreateTask(c)
	})
	return r
}

func TestSignupValidation(t *testing.T) {
	router := setupRouter()

	body := []byte(`{"email":"invalid","password":"password123"}`)
	req, _ := http.NewRequest("POST", "/api/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLoginValidation(t *testing.T) {
	router := setupRouter()

	body := []byte(`{"email":"test@example.com"}`)
	req, _ := http.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTaskModelCreation(t *testing.T) {
	now := time.Now()
	task := models.Task{
		ID:       1,
		UserID:   1,
		Title:    "Test Task",
		Status:   "pending",
		Priority: "high",
		DueDate:  &now,
	}

	assert.Equal(t, "Test Task", task.Title)
	assert.Equal(t, "pending", task.Status)
	assert.Equal(t, "high", task.Priority)
}
