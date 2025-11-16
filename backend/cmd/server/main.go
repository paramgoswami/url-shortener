package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"url-shortener/backend/internal/config"
	"url-shortener/backend/internal/repository"
	"url-shortener/backend/internal/router"
)

func main() {

	configPath := getConfigPath()
	err := config.Load(configPath)
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// DB Connection
	err = repository.InitiateDBConnection(config.ApplicationConfig.Database.URL)
	if err != nil {
		fmt.Printf("Error initializing PostgreSQL database connection: %v\n", err)
		os.Exit(1)
	}
	defer repository.CloseDBConnection()
	log.Println("✓ PostgreSQL database connection initialized successfully")

	// Redis Connection
	err = repository.InitiateRedisConnection(config.ApplicationConfig.Redis.URL)
	if err != nil {
		fmt.Printf("Error initializing Redis connection: %v\n", err)
		os.Exit(1)
	}
	defer repository.CloseRedisConnection()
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
