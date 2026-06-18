package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/media-service/internal/repository"
)

type uploadSessionRequest struct {
	PropertyID string `json:"property_id"`
	MediaType  string `json:"media_type"`
	Purpose    string `json:"purpose"`
}

type mediaAssetRequest struct {
	ID            string `json:"id"`
	PropertyID    string `json:"property_id"`
	MediaType     string `json:"media_type"`
	Purpose       string `json:"purpose"`
	StoragePath   string `json:"storage_path"`
	ContentType   string `json:"content_type"`
	SizeBytes     int64  `json:"size_bytes"`
	Checksum      string `json:"checksum"`
	Visibility    string `json:"visibility"`
	PublicURL     string `json:"public_url"`
	StorageBucket string `json:"storage_bucket"`
}

func (api *API) handleCreateUploadSession(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request uploadSessionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	session, err := api.repo.CreateUploadSession(r.Context(), repository.UploadSessionInput{
		UserID:     userID,
		PropertyID: request.PropertyID,
		MediaType:  request.MediaType,
		Purpose:    request.Purpose,
	})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, session)
}

func (api *API) handleCreateMediaAsset(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request mediaAssetRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	asset, err := api.repo.CreateMediaAsset(r.Context(), repository.MediaAssetInput{
		ID:            request.ID,
		OwnerUserID:   userID,
		PropertyID:    request.PropertyID,
		MediaType:     request.MediaType,
		Purpose:       request.Purpose,
		StoragePath:   request.StoragePath,
		ContentType:   request.ContentType,
		SizeBytes:     request.SizeBytes,
		Checksum:      request.Checksum,
		Visibility:    request.Visibility,
		PublicURL:     request.PublicURL,
		StorageBucket: request.StorageBucket,
	})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, asset)
}

func (api *API) handleGetOwnerMediaAsset(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	asset, err := api.repo.GetOwnerMediaAsset(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "media asset not found")
		return
	}
	response.Write(w, r, http.StatusOK, asset)
}

func (api *API) handleDeleteOwnerMediaAsset(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	if err := api.repo.DeleteOwnerMediaAsset(r.Context(), userID, r.PathValue("id")); err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "private media asset not found")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": "deleted"})
}
