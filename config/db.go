package config

import (
	"fmt"
	"log"
	"os"

	"task-manager-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	databaseURL := os.Getenv("DATABASE_URL")
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	sslmode := os.Getenv("DB_SSLMODE")

	if sslmode == "" {
		sslmode = "disable"
	}

	dsn := databaseURL
	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
			host,
			user,
			password,
			dbname,
			port,
			sslmode,
		)
	}
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database!\n", err)
	}

	fmt.Println("Connected to Database")

	// Migrate the schema
	err = db.AutoMigrate(&models.User{}, &models.Task{}, &models.Attachment{}, &models.ActivityLog{})
	if err != nil {
		log.Fatal("Failed to migrate database!\n", err)
	}

	DB = db
}
