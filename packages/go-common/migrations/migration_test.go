package migrations

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverRequiresPairedImmutableMigrationFiles(t *testing.T) {
	directory := t.TempDir()
	writeTestMigration(t, directory, "000001_init.up.sql", "SELECT 1;")
	writeTestMigration(t, directory, "000001_init.down.sql", "SELECT 2;")
	writeTestMigration(t, directory, "000002_indexes.up.sql", "SELECT 3;")
	writeTestMigration(t, directory, "000002_indexes.down.sql", "SELECT 4;")

	migrations, err := Discover(directory)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if len(migrations) != 2 || migrations[0].Version != 1 || migrations[1].Version != 2 {
		t.Fatalf("unexpected migrations: %+v", migrations)
	}
	if migrations[0].Checksum == "" {
		t.Fatal("up migration checksum was not calculated")
	}
}

func TestDiscoverRejectsUnpairedMigration(t *testing.T) {
	directory := t.TempDir()
	writeTestMigration(t, directory, "000001_init.up.sql", "SELECT 1;")
	if _, err := Discover(directory); err == nil {
		t.Fatal("expected unpaired migration error")
	}
}

func TestDiscoverChecksumProtectsUpAndDownFiles(t *testing.T) {
	directory := t.TempDir()
	writeTestMigration(t, directory, "000001_init.up.sql", "SELECT 1;")
	downPath := filepath.Join(directory, "000001_init.down.sql")
	writeTestMigration(t, directory, "000001_init.down.sql", "SELECT 2;")

	before, err := Discover(directory)
	if err != nil {
		t.Fatalf("discover before change: %v", err)
	}
	if err := os.WriteFile(downPath, []byte("SELECT 3;"), 0o600); err != nil {
		t.Fatalf("change down migration: %v", err)
	}
	after, err := Discover(directory)
	if err != nil {
		t.Fatalf("discover after change: %v", err)
	}
	if before[0].Checksum == after[0].Checksum {
		t.Fatal("changing the down migration did not change the immutable checksum")
	}
}

func TestDiscoverRejectsMisnamedSQLFile(t *testing.T) {
	directory := t.TempDir()
	writeTestMigration(t, directory, "migration.sql", "SELECT 1;")
	if _, err := Discover(directory); err == nil {
		t.Fatal("expected invalid migration filename error")
	}
}

func TestRepositoryMigrationDirectoryIsValid(t *testing.T) {
	directory := filepath.Join("..", "..", "..", "migrations")
	if err := ValidateDirectory(directory); err != nil {
		t.Fatalf("validate repository migrations: %v", err)
	}
}

func writeTestMigration(t *testing.T, directory, name, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), []byte(contents), 0o600); err != nil {
		t.Fatalf("write migration: %v", err)
	}
}
