package httpapi

import (
	"database/sql"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/tour-service/internal/repository"
)

type createTourJobRequest struct {
	VideoMediaAssetID string `json:"video_media_asset_id"`
}

func (api *API) handleOwnerCreateTourJob(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request createTourJobRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	job, err := api.repo.CreateTourJob(r.Context(), repository.CreateTourJobInput{
		PropertyID:        r.PathValue("id"),
		OwnerUserID:       ownerID,
		VideoMediaAssetID: request.VideoMediaAssetID,
	})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, job)
}

func (api *API) handleOwnerGetTourJob(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	job, err := api.repo.GetOwnerTourJob(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found")
		return
	}
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) handleOwnerCancelTourJob(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	job, err := api.repo.CancelOwnerTourJob(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "cancellable tour job not found")
		return
	}
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) handleOwnerPublishTour(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	tour, err := api.repo.PublishOwnerTour(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		if err == sql.ErrNoRows {
			writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "tour not ready or not found")
			return
		}
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "could not publish tour")
		return
	}
	response.Write(w, r, http.StatusOK, tour)
}

func (api *API) handlePublicTour(w http.ResponseWriter, r *http.Request) {
	tour, err := api.repo.GetPublishedTourBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "tour not ready")
		return
	}
	response.Write(w, r, http.StatusOK, tour)
}

func (api *API) handlePublicTourManifest(w http.ResponseWriter, r *http.Request) {
	tour, err := api.repo.GetPublishedTourBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "tour manifest not ready")
		return
	}
	response.Write(w, r, http.StatusOK, tour.Manifest)
}
