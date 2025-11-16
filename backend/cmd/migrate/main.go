package main

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// Get database URL from environment variable
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Printf("Error: DATABASE_URL environment variable is not set\n")
		log.Printf("Example: postgresql://user:password@host:port/database\n")
		os.Exit(1)
	}

	// Connect to database
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Printf("Error connecting to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Printf("Error pinging database: %v\n", err)
		os.Exit(1)
	}

	log.Println("✓ Connected to database successfully")

	// Read SQL file
	sqlPath := filepath.Join("internal", "repository", "schema", "postgresql.sql")
	sqlBytes, err := os.ReadFile(sqlPath)
	if err != nil {
		log.Printf("Error reading SQL file: %v\n", err)
		os.Exit(1)
	}

	sqlContent := string(sqlBytes)
	log.Println("✓ Read SQL file")

	// Execute the entire SQL script
	// PostgreSQL supports multiple statements in a single Exec call
	_, err = db.Exec(sqlContent)
	if err != nil {
		log.Printf("Error executing SQL: %v\n", err)
		os.Exit(1)
	}

	log.Println("\n✓ Database schema created successfully!")
}
