package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"

	"github.com/stevenmartinez94/todo-echo-gorm/internal/db"
	"github.com/stevenmartinez94/todo-echo-gorm/internal/routes"
	"github.com/stevenmartinez94/todo-echo-gorm/internal/task"
)

func main() {
	_ = godotenv.Load() // no-op if .env missing

	app := echo.New()

	// connect DB with retry (helps when orchestrated with docker compose)
	attempts := 20
	if v, err := strconv.Atoi(os.Getenv("DB_CONNECT_ATTEMPTS")); err == nil && v > 0 {
		attempts = v
	}
	gdb, err := db.ConnectWithRetry(attempts, 2*time.Second)
	if err != nil {
		log.Fatalf("could not connect to DB: %v", err)
	}

	// migrations
	if err := gdb.AutoMigrate(&task.Task{}); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}

	// routes
	routes.Register(app, gdb)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	if err := app.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
