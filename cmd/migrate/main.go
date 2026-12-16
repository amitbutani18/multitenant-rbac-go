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
	ctx := context.Background()
	if os.Getenv("SKIP_SEED") == "1" {
		if err := database.Migrate(ctx, databaseURL, "database/migrations"); err != nil {
			fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("migrations applied")
		return
	}
	if err := database.Apply(ctx, databaseURL, "database/migrations", "database/seed/seed.sql"); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("migrations and seed applied")
}
