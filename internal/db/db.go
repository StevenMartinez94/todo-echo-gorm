package db

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func dsnFromEnv() string {
	if v := os.Getenv("MYSQL_DSN"); v != "" {
		return v
	}
	host := getenv("MYSQL_HOST", "localhost")
	port := getenv("MYSQL_PORT", "3306")
	user := getenv("MYSQL_USER", "root")
	pass := getenv("MYSQL_PASSWORD", "")
	name := getenv("MYSQL_DB", "test")
	params := "parseTime=true&charset=utf8mb4&loc=Local"
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", user, pass, host, port, name, params)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func ConnectWithRetry(maxAttempts int, delay time.Duration) (*gorm.DB, error) {
	dsn := dsnFromEnv()
	var gdb *gorm.DB
	var err error
	for i := 1; i <= maxAttempts; i++ {
		gdb, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			return gdb, nil
		}
		log.Printf("[db] attempt %d/%d failed: %v", i, maxAttempts, err)
		time.Sleep(delay)
	}
	return nil, err
}
