package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// Get database URL from environment variable
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		fmt.Fprintf(os.Stderr, "Error: DATABASE_URL environment variable is not set\n")
		fmt.Fprintf(os.Stderr, "Example: postgresql://user:password@host:port/database\n")
		os.Exit(1)
	}

	// Connect to database
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		fmt.Fprintf(os.Stderr, "Error pinging database: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✓ Connected to database successfully")

	// Read SQL file
	sqlPath := filepath.Join("internal", "repository", "schema", "postgresql.sql")
	sqlBytes, err := os.ReadFile(sqlPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading SQL file: %v\n", err)
		os.Exit(1)
	}

	sqlContent := string(sqlBytes)
	fmt.Println("✓ Read SQL file")

	// Execute the entire SQL script
	// PostgreSQL supports multiple statements in a single Exec call
	_, err = db.Exec(sqlContent)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error executing SQL: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✓ Database schema created successfully!")
}
