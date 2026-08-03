package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	logic "github.com/cryptogate/realestate/services/reconstruction-service/internal/logic/reconstruction"
	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

type fakeProvider struct {
	status         string
	assetCalls     int
	statusJobID    string
	returnedAssets *provider.ReconstructionAssets
}

func (f *fakeProvider) CreateJob(context.Context, provider.CreateReconstructionJobInput) (*provider.ReconstructionJob, error) {
	return nil, nil
}

func (f *fakeProvider) GetJobStatus(_ context.Context, jobID string) (*provider.ReconstructionJobStatus, error) {
	f.statusJobID = jobID
	return &provider.ReconstructionJobStatus{ProviderJobID: jobID, Status: f.status}, nil
}

func (f *fakeProvider) GetAssets(context.Context, string) (*provider.ReconstructionAssets, error) {
	f.assetCalls++
	return f.returnedAssets, nil
}

func (*fakeProvider) CancelJob(context.Context, string) error    { return nil }
func (*fakeProvider) DeleteAssets(context.Context, string) error { return nil }

type fakeStore struct {
	reviewJobID string
	review      logic.QualityReview
}

func (*fakeStore) GetProviderJob(context.Context, string) (*logic.ProviderJob, error) {
	return &logic.ProviderJob{ProviderJobID: "task-1"}, nil
}

func (*fakeStore) PromoteValidatedAssets(context.Context, string, logic.AssetPromotion) error {
	return nil
}

func (f *fakeStore) ReviewQuality(_ context.Context, jobID string, review logic.QualityReview) error {
	f.reviewJobID = jobID
	f.review = review
	return nil
}

func TestInternalRoutesRequireToken(t *testing.T) {
	t.Parallel()
	api := New(nil, nil, &fakeProvider{status: "processing"}, "internal-secret")
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)
	req := httptest.NewRequest(http.MethodGet, "/v1/internal/reconstruction/provider-jobs/task-1/status", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", response.Code)
	}
}

func TestLiveStatusSupportsExistingProviderTask(t *testing.T) {
	t.Parallel()
	providerClient := &fakeProvider{status: "processing"}
	api := New(nil, nil, providerClient, "")
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)
	req := httptest.NewRequest(http.MethodGet, "/v1/internal/reconstruction/provider-jobs/ffe58/status", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if providerClient.statusJobID != "ffe58" {
		t.Fatalf("provider job id = %q", providerClient.statusJobID)
	}
}

func TestAssetsRemainUnavailableWhileProcessing(t *testing.T) {
	t.Parallel()
	providerClient := &fakeProvider{status: "processing"}
	api := New(nil, nil, providerClient, "")
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)
	req := httptest.NewRequest(http.MethodGet, "/v1/internal/reconstruction/provider-jobs/task-1/assets", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)
	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if providerClient.assetCalls != 0 {
		t.Fatal("asset URL must not be requested before completion")
	}
}

func TestQualityReviewIsExplicit(t *testing.T) {
	t.Parallel()
	store := &fakeStore{}
	api := New(store, nil, nil, "")
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)
	body := `{"passed":true,"score":91,"expected_area_count":2,"expected_floors":1,"navigation_verified":true,"areas":[{"name":"living room","floor":1,"present":true,"recognizable":true,"navigable":true},{"name":"kitchen","floor":1,"present":true,"recognizable":true,"navigable":true}],"reasons":["recognizable home","navigation verified"]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/internal/reconstruction/provider-jobs/task-1/quality-review", strings.NewReader(body))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if store.reviewJobID != "task-1" || !store.review.Passed || store.review.Score != 91 {
		t.Fatalf("unexpected review: %#v", store.review)
	}
}

func TestPreflightRejectsIncompleteRoomCoverageBeforeProviderSubmission(t *testing.T) {
	t.Parallel()
	api := New(nil, nil, nil, "")
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)
	body := `{"duration_seconds":35,"width":1080,"height":1920,"frames_per_second":30,"bitrate_bits":15000000,"original_file":true,"moving_subjects":true,"expected_floors":1,"areas":[{"name":"living room","floor":1,"duration_seconds":20,"loops":1},{"name":"separate room","floor":1,"duration_seconds":15,"loops":1}],"transitions":[]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/internal/reconstruction/preflight", strings.NewReader(body))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, req)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"passed":false`) {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
}
