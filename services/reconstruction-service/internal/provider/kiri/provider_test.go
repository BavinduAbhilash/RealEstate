package kiri

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	baseprovider "github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

func TestCreateJobStreamsOriginalVideo(t *testing.T) {
	t.Parallel()
	videoPath := filepath.Join(t.TempDir(), "original.mov")
	original := []byte("original-high-quality-video-bytes")
	if err := os.WriteFile(videoPath, original, 0o600); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/3dgs/video" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Fatalf("unexpected authorization header %q", got)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		if got := r.FormValue("isMesh"); got != "0" {
			t.Fatalf("isMesh = %q", got)
		}
		if got := r.FormValue("isMask"); got != "0" {
			t.Fatalf("isMask = %q", got)
		}
		file, header, err := r.FormFile("videoFile")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		body, err := io.ReadAll(file)
		if err != nil {
			t.Fatal(err)
		}
		if string(body) != string(original) {
			t.Fatalf("uploaded body was modified: %q", body)
		}
		if header.Filename != "original.mov" {
			t.Fatalf("filename = %q", header.Filename)
		}
		writeJSON(t, w, map[string]any{
			"code": 200,
			"msg":  "success",
			"ok":   true,
			"data": map[string]any{"serialize": "task-123", "calculateType": 3},
		})
	}))
	defer server.Close()

	client := New("secret", server.URL, server.Client())
	job, err := client.CreateJob(context.Background(), baseprovider.CreateReconstructionJobInput{VideoAssetURL: videoPath})
	if err != nil {
		t.Fatal(err)
	}
	if job.ProviderName != "kiri" || job.ProviderJobID != "task-123" || job.Status != "processing" {
		t.Fatalf("unexpected job: %#v", job)
	}
}

func TestCreateJobStreamsPhotoSet(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	images := make([]string, 20)
	for index := range images {
		images[index] = filepath.Join(directory, fmt.Sprintf("frame-%03d.jpg", index))
		if err := os.WriteFile(images[index], []byte(fmt.Sprintf("frame-%03d", index)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/3dgs/image" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		if got := len(r.MultipartForm.File["imagesFiles"]); got != 20 {
			t.Fatalf("image count = %d", got)
		}
		writeJSON(t, w, map[string]any{
			"code": 0, "msg": "success", "ok": true,
			"data": map[string]any{"serialize": "image-task", "calculateType": 3},
		})
	}))
	defer server.Close()
	client := New("secret", server.URL, server.Client())
	job, err := client.CreateJob(context.Background(), baseprovider.CreateReconstructionJobInput{ImageAssetURLs: images})
	if err != nil {
		t.Fatal(err)
	}
	if job.ProviderJobID != "image-task" {
		t.Fatalf("unexpected job: %#v", job)
	}
}

func TestGetJobStatusMapsKIRIStates(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("serialize") != "task-123" {
			t.Fatalf("missing serialize query")
		}
		writeJSON(t, w, map[string]any{
			"code": 0,
			"msg":  "success",
			"ok":   true,
			"data": map[string]any{"serialize": "task-123", "status": 2},
		})
	}))
	defer server.Close()

	client := New("secret", server.URL, server.Client())
	status, err := client.GetJobStatus(context.Background(), "task-123")
	if err != nil {
		t.Fatal(err)
	}
	if status.Status != "completed" || status.Progress != 100 {
		t.Fatalf("unexpected status: %#v", status)
	}
}

func TestGetAssetsReturnsShortLivedArchive(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{
			"code": 0,
			"msg":  "success",
			"ok":   true,
			"data": map[string]any{"serialize": "task-123", "modelUrl": "https://assets.example/model.zip"},
		})
	}))
	defer server.Close()

	client := New("secret", server.URL, server.Client())
	assets, err := client.GetAssets(context.Background(), "task-123")
	if err != nil {
		t.Fatal(err)
	}
	if len(assets.Assets) != 1 || assets.Assets[0].Type != "reconstruction_archive" || assets.Assets[0].Format != "zip" {
		t.Fatalf("unexpected assets: %#v", assets)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatal(err)
	}
}
