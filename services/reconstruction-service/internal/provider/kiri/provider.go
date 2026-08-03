package kiri

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

const defaultBaseURL = "https://api.kiriengine.app/api/v1/open"

var ErrUnsupported = errors.New("operation is not supported by KIRI Engine")

// Provider implements KIRI Engine's asynchronous 3D Gaussian Splat API.
// Video bodies are streamed into the multipart request so a high-resolution
// capture is never buffered in application memory or recompressed.
type Provider struct {
	APIKey  string
	BaseURL string
	Client  *http.Client
}

func New(apiKey, baseURL string, client *http.Client) Provider {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultBaseURL
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Minute}
	}
	return Provider{
		APIKey:  strings.TrimSpace(apiKey),
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Client:  client,
	}
}

func (p Provider) CreateJob(ctx context.Context, input provider.CreateReconstructionJobInput) (*provider.ReconstructionJob, error) {
	useImages := len(input.ImageAssetURLs) > 0
	if useImages && (len(input.ImageAssetURLs) < 20 || len(input.ImageAssetURLs) > 300) {
		return nil, errors.New("KIRI image reconstruction requires between 20 and 300 images")
	}
	if !useImages && strings.TrimSpace(input.VideoAssetURL) == "" {
		return nil, errors.New("video asset URL or image asset URLs are required")
	}
	if err := p.validate(); err != nil {
		return nil, err
	}

	bodyReader, bodyWriter := io.Pipe()
	multipartWriter := multipart.NewWriter(bodyWriter)
	go func() {
		var writeErr error
		if useImages {
			writeErr = p.writeImageUpload(ctx, multipartWriter, input.ImageAssetURLs)
		} else {
			writeErr = p.writeVideoUpload(ctx, multipartWriter, input.VideoAssetURL)
		}
		if closeErr := multipartWriter.Close(); writeErr == nil {
			writeErr = closeErr
		}
		_ = bodyWriter.CloseWithError(writeErr)
	}()

	uploadPath := "/3dgs/video"
	if useImages {
		uploadPath = "/3dgs/image"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+uploadPath, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create KIRI upload request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.APIKey)
	req.Header.Set("Content-Type", multipartWriter.FormDataContentType())

	var response apiEnvelope[createJobData]
	if err := p.doJSON(req, &response); err != nil {
		return nil, fmt.Errorf("submit KIRI 3DGS capture: %w", err)
	}
	if response.Data.Serialize == "" {
		return nil, errors.New("submit KIRI 3DGS capture: response did not include a task identifier")
	}
	return &provider.ReconstructionJob{
		ProviderName:  "kiri",
		ProviderJobID: response.Data.Serialize,
		Status:        "processing",
	}, nil
}

func (p Provider) GetJobStatus(ctx context.Context, providerJobID string) (*provider.ReconstructionJobStatus, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(p.BaseURL + "/model/getStatus")
	if err != nil {
		return nil, err
	}
	query := endpoint.Query()
	query.Set("serialize", providerJobID)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	var response apiEnvelope[jobStatusData]
	if err := p.doJSON(req, &response); err != nil {
		return nil, fmt.Errorf("retrieve KIRI job status: %w", err)
	}
	status, progress, errorMessage := mapStatus(response.Data.Status)
	return &provider.ReconstructionJobStatus{
		ProviderJobID: providerJobID,
		Status:        status,
		Progress:      progress,
		ErrorMessage:  errorMessage,
	}, nil
}

func (p Provider) GetAssets(ctx context.Context, providerJobID string) (*provider.ReconstructionAssets, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(p.BaseURL + "/model/getModelZip")
	if err != nil {
		return nil, err
	}
	query := endpoint.Query()
	query.Set("serialize", providerJobID)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	var response apiEnvelope[modelZipData]
	if err := p.doJSON(req, &response); err != nil {
		return nil, fmt.Errorf("retrieve KIRI model archive: %w", err)
	}
	if response.Data.ModelURL == "" {
		return nil, errors.New("retrieve KIRI model archive: response did not include a download URL")
	}
	return &provider.ReconstructionAssets{
		ProviderJobID: providerJobID,
		Assets: []provider.ReconstructionAsset{{
			Type:      "reconstruction_archive",
			Format:    "zip",
			SourceURL: response.Data.ModelURL,
		}},
	}, nil
}

func (Provider) CancelJob(context.Context, string) error { return ErrUnsupported }

func (Provider) DeleteAssets(context.Context, string) error { return ErrUnsupported }

func (p Provider) validate() error {
	if p.APIKey == "" {
		return errors.New("KIRI API key is required")
	}
	if p.BaseURL == "" {
		return errors.New("KIRI base URL is required")
	}
	if p.Client == nil {
		return errors.New("KIRI HTTP client is required")
	}
	return nil
}

func (p Provider) writeVideoUpload(ctx context.Context, writer *multipart.Writer, assetURL string) error {
	if err := writer.WriteField("isMesh", "0"); err != nil {
		return err
	}
	if err := writer.WriteField("isMask", "0"); err != nil {
		return err
	}
	video, fileName, contentType, err := p.openAsset(ctx, assetURL, "video/mp4")
	if err != nil {
		return err
	}
	defer video.Close()

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="videoFile"; filename=%q`, fileName))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(part, video)
	return err
}

func (p Provider) writeImageUpload(ctx context.Context, writer *multipart.Writer, assetURLs []string) error {
	if err := writer.WriteField("isMesh", "0"); err != nil {
		return err
	}
	if err := writer.WriteField("isMask", "0"); err != nil {
		return err
	}
	for _, assetURL := range assetURLs {
		image, fileName, contentType, err := p.openAsset(ctx, assetURL, "image/jpeg")
		if err != nil {
			return err
		}
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="imagesFiles"; filename=%q`, fileName))
		header.Set("Content-Type", contentType)
		part, partErr := writer.CreatePart(header)
		if partErr == nil {
			_, partErr = io.Copy(part, image)
		}
		closeErr := image.Close()
		if partErr != nil {
			return partErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func (p Provider) openAsset(ctx context.Context, assetURL, fallbackContentType string) (io.ReadCloser, string, string, error) {
	parsed, err := url.Parse(assetURL)
	if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") {
		req, requestErr := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
		if requestErr != nil {
			return nil, "", "", requestErr
		}
		response, requestErr := p.Client.Do(req)
		if requestErr != nil {
			return nil, "", "", fmt.Errorf("open remote video: %w", requestErr)
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			defer response.Body.Close()
			_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
			return nil, "", "", fmt.Errorf("open remote video: HTTP %d", response.StatusCode)
		}
		fileName := filepath.Base(parsed.Path)
		if fileName == "." || fileName == "/" || fileName == "" {
			fileName = "capture.mp4"
		}
		return response.Body, fileName, assetContentType(fileName, response.Header.Get("Content-Type"), fallbackContentType), nil
	}

	localPath := assetURL
	if parsed != nil && parsed.Scheme == "file" {
		localPath = parsed.Path
		if parsed.Host != "" {
			localPath = "//" + parsed.Host + parsed.Path
		}
	}
	file, openErr := os.Open(filepath.FromSlash(localPath))
	if openErr != nil {
		return nil, "", "", fmt.Errorf("open local video: %w", openErr)
	}
	fileName := filepath.Base(localPath)
	return file, fileName, assetContentType(fileName, "", fallbackContentType), nil
}

func (p Provider) doJSON(req *http.Request, destination any) error {
	response, err := p.Client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.Unmarshal(body, destination); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	var envelope apiResult
	if err := json.Unmarshal(body, &envelope); err != nil {
		return err
	}
	if !envelope.OK {
		return fmt.Errorf("KIRI API error %d: %s", envelope.Code, envelope.Message)
	}
	return nil
}

func assetContentType(fileName, supplied, fallback string) string {
	expectedPrefix := strings.SplitN(fallback, "/", 2)[0] + "/"
	if strings.HasPrefix(strings.ToLower(supplied), expectedPrefix) {
		return strings.Split(supplied, ";")[0]
	}
	if detected := mime.TypeByExtension(strings.ToLower(filepath.Ext(fileName))); strings.HasPrefix(detected, expectedPrefix) {
		return detected
	}
	return fallback
}

func mapStatus(status int) (string, int, string) {
	switch status {
	case -1:
		return "uploading", 5, ""
	case 0:
		return "processing", 50, ""
	case 1:
		return "failed", 100, "KIRI reconstruction failed"
	case 2:
		return "completed", 100, ""
	case 3:
		return "queued", 10, ""
	case 4:
		return "expired", 100, "KIRI reconstruction assets expired"
	default:
		return "unknown", 0, "unrecognized KIRI status " + strconv.Itoa(status)
	}
}

type apiResult struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
	OK      bool   `json:"ok"`
}

type apiEnvelope[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
	Data    T      `json:"data"`
	OK      bool   `json:"ok"`
}

type createJobData struct {
	Serialize     string `json:"serialize"`
	CalculateType int    `json:"calculateType"`
}

type jobStatusData struct {
	Serialize string `json:"serialize"`
	Status    int    `json:"status"`
}

type modelZipData struct {
	ModelURL  string `json:"modelUrl"`
	Serialize string `json:"serialize"`
}
