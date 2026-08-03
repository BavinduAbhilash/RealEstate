package artifact

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

func TestIngestDownloadsValidatesAndExtractsGaussianPLY(t *testing.T) {
	t.Parallel()
	archive := makeArchive(t, gaussianHeader(120)+strings.Repeat("x", 512), true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	ingestor := Ingestor{
		RootDir:       t.TempDir(),
		Client:        server.Client(),
		MinSplatBytes: 100,
		MinVertices:   100,
	}
	result, err := ingestor.Ingest(context.Background(), "task-123", &provider.ReconstructionAssets{
		ProviderJobID: "task-123",
		Assets: []provider.ReconstructionAsset{{
			Type: "reconstruction_archive", Format: "zip", SourceURL: server.URL,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Validation == nil || !result.Validation.Passed || result.Validation.VertexCount != 120 || result.Validation.CameraPoseCount != 3 {
		t.Fatalf("unexpected validation: %#v", result.Validation)
	}
	if len(result.Assets) != 4 {
		t.Fatalf("assets = %#v", result.Assets)
	}
	for _, asset := range result.Assets {
		if _, err := os.Stat(asset.SourceURL); err != nil {
			t.Fatalf("missing extracted asset %q: %v", asset.SourceURL, err)
		}
	}
}

func TestIngestRejectsStructurallyInvalidPLY(t *testing.T) {
	t.Parallel()
	archive := makeArchive(t, "ply\nformat binary_little_endian 1.0\nelement vertex 2\nproperty float x\nend_header\n", false)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(archive)
	}))
	defer server.Close()
	ingestor := Ingestor{RootDir: t.TempDir(), Client: server.Client(), MinSplatBytes: 1, MinVertices: 1}
	result, err := ingestor.Ingest(context.Background(), "task-123", &provider.ReconstructionAssets{
		Assets: []provider.ReconstructionAsset{{Type: "reconstruction_archive", Format: "zip", SourceURL: server.URL}},
	})
	if err == nil {
		t.Fatal("expected invalid PLY to be rejected")
	}
	if result == nil || result.Validation == nil || result.Validation.Passed {
		t.Fatalf("unexpected validation: %#v", result)
	}
}

func makeArchive(t *testing.T, ply string, withPreview bool) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	plyFile, err := writer.Create("3DGS.ply")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plyFile.Write([]byte(ply)); err != nil {
		t.Fatal(err)
	}
	if withPreview {
		preview, err := writer.Create("3DModel.jpg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := preview.Write([]byte("jpeg-preview")); err != nil {
			t.Fatal(err)
		}
	}
	cameras, err := writer.Create("cameras.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cameras.Write([]byte(`[
  {"position":[0,1,2],"rotation":[[1,0,0],[0,1,0],[0,0,1]]},
  {"position":[1,1,2],"rotation":[[1,0,0],[0,1,0],[0,0,1]]},
  {"position":[2,1,2],"rotation":[[1,0,0],[0,1,0],[0,0,1]]}
]`)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func gaussianHeader(vertices int) string {
	properties := []string{
		"x", "y", "z", "f_dc_0", "f_dc_1", "f_dc_2", "opacity",
		"scale_0", "scale_1", "scale_2", "rot_0", "rot_1", "rot_2", "rot_3",
	}
	var builder strings.Builder
	builder.WriteString("ply\nformat binary_little_endian 1.0\nelement vertex ")
	builder.WriteString(strconv.Itoa(vertices))
	builder.WriteByte('\n')
	for _, property := range properties {
		builder.WriteString("property float ")
		builder.WriteString(property)
		builder.WriteByte('\n')
	}
	builder.WriteString("end_header\n")
	return builder.String()
}
