package controllers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"task-manager-backend/config"
	"task-manager-backend/models"
	"task-manager-backend/utils"

	"github.com/gin-gonic/gin"
)

func logActivity(taskID uint, userID uint, action string, details string) {
	log := models.ActivityLog{
		TaskID:  taskID,
		UserID:  userID,
		Action:  action,
		Details: details,
	}
	config.DB.Create(&log)
}

func GetTaskActivities(c *gin.Context) {
	taskID := c.Param("id")
	var activities []models.ActivityLog
	config.DB.Where("task_id = ?", taskID).Order("created_at desc").Find(&activities)
	c.JSON(http.StatusOK, activities)
}

func UploadAttachment(c *gin.Context) {
	taskID := c.Param("id")
	userID, _ := c.Get("userID")

	// Verify task exists and belongs to user
	var task models.Task
	if err := config.DB.Where("id = ?", taskID).First(&task).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	userRole, _ := c.Get("userRole")
	if userRole != "admin" && task.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to get file"})
		return
	}

	filename := fmt.Sprintf("%d_%d_%s", task.ID, time.Now().Unix(), file.Filename)
	savePath := filepath.Join("uploads", filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	fileURL := "/uploads/" + filename
	attachment := models.Attachment{
		TaskID:   task.ID,
		FileName: file.Filename,
		FileURL:  fileURL,
	}

	config.DB.Create(&attachment)
	logActivity(task.ID, userID.(uint), "attachment_added", "Added file: "+file.Filename)
	utils.BroadcastEvent("task_updated", gin.H{"task_id": task.ID})

	c.JSON(http.StatusCreated, attachment)
}
