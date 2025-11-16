package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"url-shortener/backend/internal/config"
	"url-shortener/backend/internal/repository/postgres"
	"url-shortener/backend/internal/repository/redis"
	"url-shortener/backend/internal/router"
)

func main() {

	configPath := getConfigPath()
	err := config.Load(configPath)
	if err != nil {
		log.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// DB Connection
	err = postgres.InitiateDBConnection(config.ApplicationConfig.Database.URL)
	if err != nil {
		log.Printf("Error initializing PostgreSQL database connection: %v\n", err)
		os.Exit(1)
	}
	defer postgres.CloseDBConnection()
	log.Println("✓ PostgreSQL database connection initialized successfully")

	// Redis Connection
	err = redis.InitiateRedisConnection(config.ApplicationConfig.Redis.URL)
	if err != nil {
		log.Printf("Error initializing Redis connection: %v\n", err)
		os.Exit(1)
	}
	defer redis.CloseRedisConnection()
	log.Println("✓ Redis connection initialized successfully")

	mux := router.Router()

	// Start server
	addr := fmt.Sprintf("%s:%s", config.ApplicationConfig.Server.Host, config.ApplicationConfig.Server.Port)
	log.Printf("Server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func getConfigPath() string {
	return "config/config.json"
}
