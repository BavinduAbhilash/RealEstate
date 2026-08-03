package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/cryptogate/realestate/services/reconstruction-service/internal/artifact"
	kiriprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider/kiri"
)

func main() {
	jobID := flag.String("job", "", "KIRI provider task identifier")
	outputDir := flag.String("out", "", "quarantine output directory")
	flag.Parse()
	if *jobID == "" {
		fatal("-job is required")
	}
	client := kiriprovider.New(os.Getenv("KIRI_API_KEY"), os.Getenv("KIRI_BASE_URL"), nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	status, err := client.GetJobStatus(ctx, *jobID)
	if err != nil {
		fatal(err.Error())
	}
	if status.Status != "completed" {
		fatal("KIRI task is not complete; current status: " + status.Status)
	}
	assets, err := client.GetAssets(ctx, *jobID)
	if err != nil {
		fatal(err.Error())
	}
	validated, err := (artifact.Ingestor{RootDir: *outputDir}).Ingest(ctx, *jobID, assets)
	if err != nil {
		if validated != nil {
			_ = json.NewEncoder(os.Stdout).Encode(validated)
		}
		fatal(err.Error())
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(validated); err != nil {
		fatal(err.Error())
	}
}

func fatal(message string) {
	_, _ = fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
