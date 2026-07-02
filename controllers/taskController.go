package controllers

import (
	"net/http"
	"strconv"
	"time"

	"task-manager-backend/config"
	"task-manager-backend/models"
	"task-manager-backend/utils"

	"github.com/gin-gonic/gin"
)

type TaskInput struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
}

func CreateTask(c *gin.Context) {
	userID, _ := c.Get("userID")

	var input TaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := models.Task{
		UserID:      userID.(uint),
		Title:       input.Title,
		Description: input.Description,
		Status:      input.Status,
		Priority:    input.Priority,
		DueDate:     input.DueDate,
	}
	if task.Status == "" {
		task.Status = "pending"
	}
	if task.Priority == "" {
		task.Priority = "medium"
	}

	if err := config.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
		return
	}

	logActivity(task.ID, userID.(uint), "created", "Task created")
	utils.BroadcastEvent("task_created", task)

	c.JSON(http.StatusCreated, task)
}

func GetTasks(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	query := config.DB.Model(&models.Task{})

	if userRole != "admin" {
		query = query.Where("user_id = ?", userID)
	}

	// Filtering
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	
	// Searching
	if search := c.Query("search"); search != "" {
		query = query.Where("title ILIKE ?", "%"+search+"%")
	}

	// Sorting
	sortBy := c.Query("sortBy")
	order := c.Query("order")
	if order != "desc" {
		order = "asc"
	}
	
	switch sortBy {
	case "due_date":
		query = query.Order("due_date " + order + " NULLS LAST")
	case "priority":
		query = query.Order("priority " + order)
	case "created_at":
		query = query.Order("created_at " + order)
	default:
		query = query.Order("created_at desc")
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	var tasks []models.Task
	var total int64

	query.Count(&total)
	query.Preload("Attachments").Offset(offset).Limit(limit).Find(&tasks)

	c.JSON(http.StatusOK, gin.H{
		"data":  tasks,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func GetTask(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")
	taskID := c.Param("id")

	var task models.Task
	query := config.DB.Where("id = ?", taskID)
	
	if userRole != "admin" {
		query = query.Where("user_id = ?", userID)
	}

	if err := query.Preload("Attachments").First(&task).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

type UpdateTaskInput struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Status      *string    `json:"status"`
	Priority    *string    `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
}

func UpdateTask(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")
	taskID := c.Param("id")

	var task models.Task
	query := config.DB.Where("id = ?", taskID)
	
	if userRole != "admin" {
		query = query.Where("user_id = ?", userID)
	}

	if err := query.First(&task).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var input UpdateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updateData := make(map[string]interface{})
	if input.Title != nil {
		updateData["title"] = *input.Title
	}
	if input.Description != nil {
		updateData["description"] = *input.Description
	}
	if input.Status != nil {
		updateData["status"] = *input.Status
	}
	if input.Priority != nil {
		updateData["priority"] = *input.Priority
	}
	if input.DueDate != nil {
		updateData["due_date"] = input.DueDate
	}

	config.DB.Model(&task).Updates(updateData)

	// Fetch updated task with attachments
	config.DB.Preload("Attachments").First(&task, task.ID)

	logActivity(task.ID, userID.(uint), "updated", "Task was updated")
	utils.BroadcastEvent("task_updated", task)

	c.JSON(http.StatusOK, task)
}

func DeleteTask(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")
	taskID := c.Param("id")

	var task models.Task
	query := config.DB.Where("id = ?", taskID)
	
	if userRole != "admin" {
		query = query.Where("user_id = ?", userID)
	}

	if err := query.First(&task).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	taskIDUint := task.ID

	config.DB.Delete(&task)

	logActivity(taskIDUint, userID.(uint), "deleted", "Task was deleted")
	utils.BroadcastEvent("task_deleted", gin.H{"id": taskIDUint})

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}
