package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cryptogate/realestate/packages/go-common/migrations"
)

func TestPrintStatusDetectsMigrationDrift(t *testing.T) {
	directory := t.TempDir()
	writeMigrationFile(t, directory, "000001_init.up.sql", "SELECT 1;")
	writeMigrationFile(t, directory, "000001_init.down.sql", "SELECT 2;")
	local, err := migrations.Discover(directory)
	if err != nil {
		t.Fatalf("discover migrations: %v", err)
	}

	applied := []migrations.AppliedMigration{{
		Version:  local[0].Version,
		Name:     local[0].Name,
		Checksum: local[0].Checksum,
	}}
	if err := printStatus(directory, applied); err != nil {
		t.Fatalf("matching status: %v", err)
	}

	applied[0].Checksum = "changed"
	if err := printStatus(directory, applied); err == nil {
		t.Fatal("expected migration drift error")
	}
}

func writeMigrationFile(t *testing.T, directory, name, statement string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), []byte(statement), 0o600); err != nil {
		t.Fatalf("write migration: %v", err)
	}
}
