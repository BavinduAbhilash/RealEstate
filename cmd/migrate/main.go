package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	command := flag.String("command", "up", "migration command: up, down, status, or validate")
	directory := flag.String("dir", "migrations", "directory containing paired migration files")
	databaseURL := flag.String("database-url", os.Getenv("DATABASE_URL"), "PostgreSQL connection URL")
	steps := flag.Int("steps", 0, "number of migrations; zero means all pending for up, while down requires a positive value")
	all := flag.Bool("all", false, "allow all applied migrations to be reverted; valid only with -command down")
	timeout := flag.Duration("timeout", 5*time.Minute, "overall migration timeout")
	flag.Parse()

	commandName := strings.ToLower(strings.TrimSpace(*command))
	switch commandName {
	case "validate":
		if err := migrations.ValidateDirectory(*directory); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("migration directory valid: %s\n", *directory)
		return
	case "up":
		if *all {
			log.Fatal("-all is valid only with -command down")
		}
		if *steps < 0 {
			log.Fatal("-steps cannot be negative")
		}
	case "down":
		if *all {
			*steps = 0
		} else if *steps <= 0 {
			log.Fatal("down requires a positive -steps value or explicit -all")
		}
	case "status":
		if *all || *steps != 0 {
			log.Fatal("status does not accept -all or -steps")
		}
	default:
		log.Fatalf("unsupported command %q", *command)
	}
	if strings.TrimSpace(*databaseURL) == "" {
		log.Fatal("database URL is required (use -database-url or DATABASE_URL)")
	}

	db, err := sql.Open("pgx", *databaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	runner := migrations.NewRunner(db, *directory)
	runner.SetOutput(func(format string, args ...any) { fmt.Printf(format+"\n", args...) })
	switch commandName {
	case "up":
		err = runner.Up(ctx, *steps)
	case "down":
		err = runner.Down(ctx, *steps)
	case "status":
		var applied []migrations.AppliedMigration
		applied, err = runner.Status(ctx)
		if err == nil {
			err = printStatus(*directory, applied)
		}
	}
	if err != nil {
		log.Fatal(err)
	}
}

func printStatus(directory string, applied []migrations.AppliedMigration) error {
	local, err := migrations.Discover(directory)
	if err != nil {
		return err
	}
	appliedByVersion := make(map[int64]migrations.AppliedMigration, len(applied))
	for _, migration := range applied {
		appliedByVersion[migration.Version] = migration
	}
	localByVersion := make(map[int64]migrations.Migration, len(local))
	var drift []string
	for _, migration := range local {
		localByVersion[migration.Version] = migration
		current, ok := appliedByVersion[migration.Version]
		if !ok {
			fmt.Printf("%06d %-36s pending\n", migration.Version, migration.Name)
			continue
		}
		state := "applied"
		if current.Name != migration.Name || current.Checksum != migration.Checksum {
			state = "DRIFT"
			drift = append(drift, fmt.Sprintf("%06d_%s", migration.Version, migration.Name))
		}
		fmt.Printf("%06d %-36s %-7s %s %dms\n", migration.Version, migration.Name, state, current.AppliedAt.UTC().Format(time.RFC3339), current.ExecutionMS)
	}
	for _, current := range applied {
		if _, ok := localByVersion[current.Version]; ok {
			continue
		}
		fmt.Printf("%06d %-36s MISSING\n", current.Version, current.Name)
		drift = append(drift, fmt.Sprintf("%06d_%s", current.Version, current.Name))
	}
	if len(drift) > 0 {
		return fmt.Errorf("migration drift detected: %s", strings.Join(drift, ", "))
	}
	return nil
}
