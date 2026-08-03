package artifact

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

type Ingestor struct {
	RootDir         string
	Client          *http.Client
	MaxArchiveBytes int64
	MinSplatBytes   int64
	MinVertices     int64
}

// Ingest downloads KIRI's short-lived archive immediately, keeps it in a
// quarantine directory, validates the Gaussian PLY, and extracts only the
// artifacts required by the renderer. It never makes an artifact public.
func (i Ingestor) Ingest(ctx context.Context, providerJobID string, assets *provider.ReconstructionAssets) (*provider.ReconstructionAssets, error) {
	if !safeJobID(providerJobID) {
		return nil, errors.New("provider job ID contains unsafe characters")
	}
	archiveURL := ""
	for _, asset := range assets.Assets {
		if asset.Type == "reconstruction_archive" && asset.Format == "zip" {
			archiveURL = asset.SourceURL
			break
		}
	}
	if archiveURL == "" {
		return nil, errors.New("provider response did not include a reconstruction ZIP")
	}
	root := strings.TrimSpace(i.RootDir)
	if root == "" {
		root = filepath.Join("var", "reconstruction")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	jobDir := filepath.Join(root, providerJobID)
	if err := os.MkdirAll(jobDir, 0o750); err != nil {
		return nil, fmt.Errorf("create reconstruction quarantine: %w", err)
	}
	archivePath := filepath.Join(jobDir, "model.zip")
	archiveBytes, err := i.download(ctx, archiveURL, archivePath)
	if err != nil {
		return nil, err
	}
	report, splatEntry, previewEntry, cameraEntry, err := i.validateArchive(archivePath, archiveBytes)
	if err != nil {
		return nil, err
	}
	if !report.Passed {
		return &provider.ReconstructionAssets{ProviderJobID: providerJobID, Validation: report}, fmt.Errorf("reconstruction artifact validation failed: %s", strings.Join(report.Reasons, "; "))
	}

	splatPath := filepath.Join(jobDir, "scene.ply")
	if err := extractZipEntry(archivePath, splatEntry, splatPath); err != nil {
		return nil, fmt.Errorf("extract Gaussian splat: %w", err)
	}
	result := &provider.ReconstructionAssets{
		ProviderJobID: providerJobID,
		Validation:    report,
		Assets: []provider.ReconstructionAsset{
			{Type: "reconstruction_archive", Format: "zip", SourceURL: archivePath, SizeBytes: archiveBytes},
			{Type: "gaussian_splat", Format: "ply", SourceURL: splatPath, SizeBytes: report.SplatBytes},
		},
	}
	cameraPath := filepath.Join(jobDir, "cameras.json")
	if err := extractZipEntry(archivePath, cameraEntry, cameraPath); err != nil {
		return nil, fmt.Errorf("extract camera metadata: %w", err)
	}
	if info, err := os.Stat(cameraPath); err == nil {
		result.Assets = append(result.Assets, provider.ReconstructionAsset{
			Type: "camera_path", Format: "json", SourceURL: cameraPath, SizeBytes: info.Size(),
		})
	}
	if previewEntry != "" {
		extension := strings.TrimPrefix(strings.ToLower(filepath.Ext(previewEntry)), ".")
		previewPath := filepath.Join(jobDir, "preview."+extension)
		if err := extractZipEntry(archivePath, previewEntry, previewPath); err == nil {
			if info, statErr := os.Stat(previewPath); statErr == nil {
				result.Assets = append(result.Assets, provider.ReconstructionAsset{
					Type: "thumbnail", Format: extension, SourceURL: previewPath, SizeBytes: info.Size(),
				})
			}
		}
	}
	return result, nil
}

func (i Ingestor) download(ctx context.Context, sourceURL, destination string) (int64, error) {
	if info, err := os.Stat(destination); err == nil && info.Size() > 0 {
		return info.Size(), nil
	}
	client := i.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Minute}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return 0, err
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, fmt.Errorf("download reconstruction archive: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return 0, fmt.Errorf("download reconstruction archive: HTTP %d", response.StatusCode)
	}
	maxBytes := i.MaxArchiveBytes
	if maxBytes <= 0 {
		maxBytes = 2_000_000_000
	}
	temporary, err := os.CreateTemp(filepath.Dir(destination), "model-*.zip.part")
	if err != nil {
		return 0, err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	written, copyErr := io.Copy(temporary, io.LimitReader(response.Body, maxBytes+1))
	closeErr := temporary.Close()
	if copyErr != nil {
		return 0, fmt.Errorf("save reconstruction archive: %w", copyErr)
	}
	if closeErr != nil {
		return 0, closeErr
	}
	if written > maxBytes {
		return 0, fmt.Errorf("reconstruction archive exceeds %d bytes", maxBytes)
	}
	if err := os.Remove(destination); err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	if err := os.Rename(temporaryPath, destination); err != nil {
		return 0, err
	}
	return written, nil
}

func (i Ingestor) validateArchive(archivePath string, archiveBytes int64) (*provider.ArtifactValidation, string, string, string, error) {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, "", "", "", fmt.Errorf("open reconstruction ZIP: %w", err)
	}
	defer reader.Close()
	var splat *zip.File
	var preview *zip.File
	var cameras *zip.File
	for _, entry := range reader.File {
		extension := strings.ToLower(filepath.Ext(entry.Name))
		if extension == ".ply" && (splat == nil || entry.UncompressedSize64 > splat.UncompressedSize64) {
			splat = entry
		}
		if (extension == ".jpg" || extension == ".jpeg" || extension == ".png" || extension == ".webp") &&
			(preview == nil || entry.UncompressedSize64 > preview.UncompressedSize64) {
			preview = entry
		}
		if extension == ".json" && strings.EqualFold(filepath.Base(entry.Name), "cameras.json") {
			cameras = entry
		}
	}
	report := &provider.ArtifactValidation{ArchiveBytes: archiveBytes, Reasons: []string{}}
	if splat == nil {
		report.Reasons = append(report.Reasons, "archive does not contain a Gaussian PLY")
		return report, "", zipEntryName(preview), zipEntryName(cameras), nil
	}
	report.SplatBytes = int64(splat.UncompressedSize64)
	minSplatBytes := i.MinSplatBytes
	if minSplatBytes <= 0 {
		minSplatBytes = 5_000_000
	}
	if report.SplatBytes < minSplatBytes {
		report.Reasons = append(report.Reasons, fmt.Sprintf("Gaussian PLY is too small: %d bytes", report.SplatBytes))
	}
	stream, err := splat.Open()
	if err != nil {
		return nil, "", "", "", err
	}
	vertexCount, properties, headerErr := readPLYHeader(stream)
	stream.Close()
	if headerErr != nil {
		report.Reasons = append(report.Reasons, headerErr.Error())
	} else {
		report.VertexCount = vertexCount
		minVertices := i.MinVertices
		if minVertices <= 0 {
			minVertices = 50_000
		}
		if vertexCount < minVertices {
			report.Reasons = append(report.Reasons, fmt.Sprintf("Gaussian PLY has too few vertices: %d", vertexCount))
		}
		for _, required := range requiredGaussianProperties() {
			if !properties[required] {
				report.Reasons = append(report.Reasons, "Gaussian PLY is missing property "+required)
			}
		}
	}
	if cameras == nil {
		report.Reasons = append(report.Reasons, "archive does not contain cameras.json")
	} else {
		cameraPoseCount, cameraErr := readCameraPoseCount(cameras)
		if cameraErr != nil {
			report.Reasons = append(report.Reasons, cameraErr.Error())
		} else {
			report.CameraPoseCount = cameraPoseCount
		}
	}
	report.Passed = len(report.Reasons) == 0
	return report, splat.Name, zipEntryName(preview), zipEntryName(cameras), nil
}

type cameraPose struct {
	Position []float64   `json:"position"`
	Rotation [][]float64 `json:"rotation"`
}

func readCameraPoseCount(entry *zip.File) (int, error) {
	const maxCameraMetadataBytes = 20 << 20
	if entry.UncompressedSize64 > maxCameraMetadataBytes {
		return 0, errors.New("cameras.json exceeds 20 MiB")
	}
	stream, err := entry.Open()
	if err != nil {
		return 0, err
	}
	defer stream.Close()
	var poses []cameraPose
	decoder := json.NewDecoder(io.LimitReader(stream, maxCameraMetadataBytes+1))
	if err := decoder.Decode(&poses); err != nil {
		return 0, errors.New("cameras.json is invalid")
	}
	if len(poses) < 3 {
		return 0, fmt.Errorf("cameras.json has too few poses: %d", len(poses))
	}
	for _, pose := range poses {
		if len(pose.Position) != 3 || len(pose.Rotation) != 3 ||
			len(pose.Rotation[0]) != 3 || len(pose.Rotation[1]) != 3 || len(pose.Rotation[2]) != 3 {
			return 0, errors.New("cameras.json contains an invalid pose")
		}
	}
	return len(poses), nil
}

func readPLYHeader(reader io.Reader) (int64, map[string]bool, error) {
	scanner := bufio.NewScanner(io.LimitReader(reader, 1<<20))
	scanner.Buffer(make([]byte, 64*1024), 1<<20)
	properties := map[string]bool{}
	var vertexCount int64
	foundEnd := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		fields := strings.Fields(line)
		if len(fields) == 3 && fields[0] == "element" && fields[1] == "vertex" {
			count, err := strconv.ParseInt(fields[2], 10, 64)
			if err != nil {
				return 0, nil, errors.New("Gaussian PLY has an invalid vertex count")
			}
			vertexCount = count
		}
		if len(fields) >= 3 && fields[0] == "property" {
			properties[fields[len(fields)-1]] = true
		}
		if line == "end_header" {
			foundEnd = true
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, nil, err
	}
	if !foundEnd {
		return 0, nil, errors.New("Gaussian PLY header is incomplete")
	}
	if vertexCount <= 0 {
		return 0, nil, errors.New("Gaussian PLY does not declare vertices")
	}
	return vertexCount, properties, nil
}

func extractZipEntry(archivePath, entryName, destination string) error {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, entry := range reader.File {
		if entry.Name != entryName {
			continue
		}
		source, err := entry.Open()
		if err != nil {
			return err
		}
		defer source.Close()
		temporary, err := os.CreateTemp(filepath.Dir(destination), "extract-*.part")
		if err != nil {
			return err
		}
		temporaryPath := temporary.Name()
		defer os.Remove(temporaryPath)
		if _, err := io.Copy(temporary, source); err != nil {
			temporary.Close()
			return err
		}
		if err := temporary.Close(); err != nil {
			return err
		}
		if err := os.Remove(destination); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return os.Rename(temporaryPath, destination)
	}
	return errors.New("ZIP entry not found")
}

func requiredGaussianProperties() []string {
	return []string{
		"x", "y", "z", "f_dc_0", "f_dc_1", "f_dc_2", "opacity",
		"scale_0", "scale_1", "scale_2", "rot_0", "rot_1", "rot_2", "rot_3",
	}
}

func zipEntryName(entry *zip.File) string {
	if entry == nil {
		return ""
	}
	return entry.Name
}

func safeJobID(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}
	for _, character := range value {
		if !(unicode.IsLetter(character) || unicode.IsDigit(character) || character == '-' || character == '_') {
			return false
		}
	}
	return true
}
