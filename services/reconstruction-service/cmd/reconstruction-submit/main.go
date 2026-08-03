package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	baseprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
	kiriprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider/kiri"
)

func main() {
	video := flag.String("video", "", "path or URL to one original video")
	images := flag.String("images", "", "glob selecting 20 to 300 ordered images")
	flag.Parse()
	if (*video == "") == (*images == "") {
		fatal("provide exactly one of -video or -images")
	}
	input := baseprovider.CreateReconstructionJobInput{VideoAssetURL: *video}
	if *images != "" {
		matches, err := filepath.Glob(*images)
		if err != nil {
			fatal(err.Error())
		}
		sort.Strings(matches)
		input.VideoAssetURL = ""
		input.ImageAssetURLs = matches
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	client := kiriprovider.New(os.Getenv("KIRI_API_KEY"), os.Getenv("KIRI_BASE_URL"), nil)
	job, err := client.CreateJob(ctx, input)
	if err != nil {
		fatal(err.Error())
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(job); err != nil {
		fatal(err.Error())
	}
}

func fatal(message string) {
	_, _ = fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
