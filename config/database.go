package config

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type DBType = *gorm.DB

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("bookkeeping.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}
	log.Println("Database connected")
}
