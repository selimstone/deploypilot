package database

import (
 "context"
 "os"
 "testing"
 "time"
)

func TestEmbeddedMigrations(t *testing.T) {
 url := os.Getenv("DATABASE_URL")
 if url == "" { t.Skip("DATABASE_URL not configured") }
 ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
 defer cancel()
 db, err := New(ctx, url)
 if err != nil { t.Fatalf("connect postgres: %v", err) }
 defer db.Close()
 if err := Migrate(ctx, db); err != nil { t.Fatalf("apply migrations: %v", err) }
 for _, table := range []string{"agents", "agent_tasks", "deployment_logs"} {
  var exists bool
  query := "SELECT to_regclass('public." + table + "') IS NOT NULL"
  if err := db.QueryRow(ctx, query).Scan(&exists); err != nil { t.Fatal(err) }
  if !exists { t.Errorf("missing table %s", table) }
 }
}
