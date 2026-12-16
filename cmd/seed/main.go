package main

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"

	"go-multitenant-rbac/internal/database"
)

func main() {
	_ = godotenv.Load()
	databaseURL := os.Getenv("MIGRATE_DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "MIGRATE_DATABASE_URL is required")
		os.Exit(1)
	}
	if err := database.Seed(context.Background(), databaseURL, "database/seed/seed.sql"); err != nil {
		fmt.Fprintf(os.Stderr, "seed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("seed applied")
}
