package migrations

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestUp(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("exige PostgreSQL de teste")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	for range 2 {
		if err := Up(ctx, db); err != nil {
			t.Fatal(err)
		}
		var count int
		err := db.QueryRowContext(ctx, `SELECT count(*) FROM goose_db_version
			WHERE version_id = 1 AND is_applied AND to_regnamespace('app') IS NOT NULL`).Scan(&count)
		if err != nil || count != 1 {
			t.Fatalf("migração inicial: %d, erro: %v", count, err)
		}
	}
}
