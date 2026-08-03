package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	baseprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
	kiriprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider/kiri"
)

func main() {
	jobs := flag.String("jobs", "", "comma-separated KIRI provider task identifiers")
	flag.Parse()
	jobIDs := splitJobIDs(*jobs)
	if len(jobIDs) == 0 {
		fatal("-jobs is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client := kiriprovider.New(os.Getenv("KIRI_API_KEY"), os.Getenv("KIRI_BASE_URL"), nil)
	statuses := make([]*baseprovider.ReconstructionJobStatus, 0, len(jobIDs))
	for _, jobID := range jobIDs {
		status, err := client.GetJobStatus(ctx, jobID)
		if err != nil {
			fatal(fmt.Sprintf("%s: %s", jobID, err))
		}
		statuses = append(statuses, status)
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(statuses); err != nil {
		fatal(err.Error())
	}
}

func splitJobIDs(value string) []string {
	var jobIDs []string
	for _, value := range strings.Split(value, ",") {
		if jobID := strings.TrimSpace(value); jobID != "" {
			jobIDs = append(jobIDs, jobID)
		}
	}
	return jobIDs
}

func fatal(message string) {
	_, _ = fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
