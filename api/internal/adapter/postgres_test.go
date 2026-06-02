package adapter

import (
	"testing"

	"github.com/kritpi/mile-tree-service/api/config"
)

func TestBuildPostgresDSN(t *testing.T) {
	cfg := config.PgConfig{
		Host:     "localhost",
		Port:     "5432",
		Database: "mile_tree",
		User:     "postgres",
		Password: "p@ss word",
	}

	got := buildPostgresDSN(cfg)
	want := "postgres://postgres:p%40ss%20word@localhost:5432/mile_tree?sslmode=disable"

	if got != want {
		t.Fatalf("buildPostgresDSN() = %q, want %q", got, want)
	}
}
