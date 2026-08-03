package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repository "github.com/cryptogate/realestate/services/media-service/internal/logic/media"
)

type fakeMediaRepository struct {
	sessionInput repository.UploadSessionInput
	assetInput   repository.MediaAssetInput
	getOwner     string
	getID        string
}

func (f *fakeMediaRepository) CreateUploadSession(ctx context.Context, input repository.UploadSessionInput) (*repository.UploadSession, error) {
	f.sessionInput = input
	return &repository.UploadSession{ID: "session-1", UserID: input.UserID, PropertyID: input.PropertyID, MediaType: input.MediaType, Purpose: input.Purpose}, nil
}

func (f *fakeMediaRepository) CreateMediaAsset(ctx context.Context, input repository.MediaAssetInput) (*repository.MediaAsset, error) {
	f.assetInput = input
	return &repository.MediaAsset{ID: "asset-1", OwnerUserID: input.OwnerUserID, PropertyID: input.PropertyID, MediaType: input.MediaType, Purpose: input.Purpose, Visibility: "private"}, nil
}

func (f *fakeMediaRepository) GetOwnerMediaAsset(ctx context.Context, ownerUserID string, mediaAssetID string) (*repository.MediaAsset, error) {
	f.getOwner = ownerUserID
	f.getID = mediaAssetID
	return &repository.MediaAsset{ID: mediaAssetID, OwnerUserID: ownerUserID, Visibility: "private"}, nil
}

func (f *fakeMediaRepository) DeleteOwnerMediaAsset(ctx context.Context, ownerUserID string, mediaAssetID string) error {
	f.getOwner = ownerUserID
	f.getID = mediaAssetID
	return nil
}

func TestCreateUploadSessionRequiresUserHeader(t *testing.T) {
	repo := &fakeMediaRepository{}
	mux := http.NewServeMux()
	ComposeMediaAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/media/upload-session", strings.NewReader(`{"property_id":"p1","media_type":"video","purpose":"walkthrough_video"}`))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rr.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/media/upload-session", strings.NewReader(`{"property_id":"p1","media_type":"video","purpose":"walkthrough_video"}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.sessionInput.UserID != "owner-1" || repo.sessionInput.MediaType != "video" {
		t.Fatalf("session input = %#v", repo.sessionInput)
	}
}

func TestCreateMediaAssetPassesOwnerAndPrivateVisibility(t *testing.T) {
	repo := &fakeMediaRepository{}
	mux := http.NewServeMux()
	ComposeMediaAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/media/assets", strings.NewReader(`{"property_id":"p1","media_type":"document","purpose":"deed","content_type":"application/pdf","size_bytes":1000}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.assetInput.OwnerUserID != "owner-1" || repo.assetInput.Visibility != "" {
		t.Fatalf("asset input = %#v", repo.assetInput)
	}
}

func TestOwnerMediaGetAndDeleteUseOwnerHeader(t *testing.T) {
	repo := &fakeMediaRepository{}
	mux := http.NewServeMux()
	ComposeMediaAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/owner/media/asset-1", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.getOwner != "owner-1" || repo.getID != "asset-1" {
		t.Fatalf("get call = %s/%s", repo.getOwner, repo.getID)
	}

	req = httptest.NewRequest(http.MethodDelete, "/v1/owner/media/asset-1", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}
