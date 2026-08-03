package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/response"
	logic "github.com/cryptogate/realestate/services/reconstruction-service/internal/logic/reconstruction"
	"github.com/cryptogate/realestate/services/reconstruction-service/internal/provider"
)

type JobStore interface {
	GetProviderJob(ctx context.Context, providerJobID string) (*logic.ProviderJob, error)
	PromoteValidatedAssets(ctx context.Context, providerJobID string, input logic.AssetPromotion) error
	ReviewQuality(ctx context.Context, providerJobID string, review logic.QualityReview) error
}

type PendingProcessor interface {
	ProcessPending(ctx context.Context, limit int) error
}

type API struct {
	store         JobStore
	processor     PendingProcessor
	provider      provider.ReconstructionProvider
	internalToken string
}

func New(store JobStore, processor PendingProcessor, reconstructionProvider provider.ReconstructionProvider, internalToken string) *API {
	return &API{
		store:         store,
		processor:     processor,
		provider:      reconstructionProvider,
		internalToken: strings.TrimSpace(internalToken),
	}
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/internal/reconstruction/provider-jobs/{id}", a.authorize(a.detail))
	mux.HandleFunc("GET /v1/internal/reconstruction/provider-jobs/{id}/status", a.authorize(a.liveStatus))
	mux.HandleFunc("GET /v1/internal/reconstruction/provider-jobs/{id}/assets", a.authorize(a.assets))
	mux.HandleFunc("POST /v1/internal/reconstruction/provider-jobs/{id}/validated-assets", a.authorize(a.promoteAssets))
	mux.HandleFunc("POST /v1/internal/reconstruction/provider-jobs/{id}/quality-review", a.authorize(a.reviewQuality))
	mux.HandleFunc("POST /v1/internal/reconstruction/process-pending", a.authorize(a.processPending))
	mux.HandleFunc("POST /v1/internal/reconstruction/preflight", a.authorize(a.preflight))
}

func (a *API) preflight(w http.ResponseWriter, r *http.Request) {
	var input logic.CapturePreflightInput
	if err := decodeJSON(w, r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	result := logic.EvaluateCapturePreflight(input)
	response.Write(w, r, http.StatusOK, result)
}

func (a *API) authorize(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.internalToken != "" && r.Header.Get("X-Internal-Token") != a.internalToken {
			response.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "valid internal token required", nil)
			return
		}
		next(w, r)
	}
}

func (a *API) detail(w http.ResponseWriter, r *http.Request) {
	if a.store == nil {
		response.WriteError(w, r, http.StatusServiceUnavailable, "STORE_UNAVAILABLE", "reconstruction store is unavailable", nil)
		return
	}
	job, err := a.store.GetProviderJob(r.Context(), r.PathValue("id"))
	if err != nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "reconstruction job not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, job)
}

func (a *API) liveStatus(w http.ResponseWriter, r *http.Request) {
	if a.provider == nil {
		response.WriteError(w, r, http.StatusServiceUnavailable, "PROVIDER_UNAVAILABLE", "reconstruction provider is unavailable", nil)
		return
	}
	status, err := a.provider.GetJobStatus(r.Context(), r.PathValue("id"))
	if err != nil {
		response.WriteError(w, r, http.StatusBadGateway, "PROVIDER_ERROR", err.Error(), nil)
		return
	}
	response.Write(w, r, http.StatusOK, status)
}

func (a *API) assets(w http.ResponseWriter, r *http.Request) {
	if a.provider == nil {
		response.WriteError(w, r, http.StatusServiceUnavailable, "PROVIDER_UNAVAILABLE", "reconstruction provider is unavailable", nil)
		return
	}
	status, err := a.provider.GetJobStatus(r.Context(), r.PathValue("id"))
	if err != nil {
		response.WriteError(w, r, http.StatusBadGateway, "PROVIDER_ERROR", err.Error(), nil)
		return
	}
	if status.Status != "completed" {
		response.WriteError(w, r, http.StatusConflict, "RECONSTRUCTION_NOT_COMPLETE", "assets are unavailable until reconstruction completes", map[string]any{"status": status.Status})
		return
	}
	assets, err := a.provider.GetAssets(r.Context(), r.PathValue("id"))
	if err != nil {
		response.WriteError(w, r, http.StatusBadGateway, "PROVIDER_ERROR", err.Error(), nil)
		return
	}
	response.Write(w, r, http.StatusOK, assets)
}

func (a *API) promoteAssets(w http.ResponseWriter, r *http.Request) {
	if a.store == nil {
		response.WriteError(w, r, http.StatusServiceUnavailable, "STORE_UNAVAILABLE", "reconstruction store is unavailable", nil)
		return
	}
	var input logic.AssetPromotion
	if err := decodeJSON(w, r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	if err := a.store.PromoteValidatedAssets(r.Context(), r.PathValue("id"), input); err != nil {
		response.WriteError(w, r, http.StatusConflict, "ASSET_PROMOTION_REJECTED", err.Error(), nil)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"provider_job_id": r.PathValue("id"), "assets_promoted": len(input.Assets)})
}

func (a *API) reviewQuality(w http.ResponseWriter, r *http.Request) {
	if a.store == nil {
		response.WriteError(w, r, http.StatusServiceUnavailable, "STORE_UNAVAILABLE", "reconstruction store is unavailable", nil)
		return
	}
	var input logic.QualityReview
	if err := decodeJSON(w, r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	if err := input.ValidateForPublication(); err != nil {
		response.WriteError(w, r, http.StatusConflict, "QUALITY_REVIEW_REJECTED", err.Error(), nil)
		return
	}
	if err := a.store.ReviewQuality(r.Context(), r.PathValue("id"), input); err != nil {
		response.WriteError(w, r, http.StatusConflict, "QUALITY_REVIEW_REJECTED", err.Error(), nil)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{
		"provider_job_id": r.PathValue("id"), "passed": input.Passed, "score": input.Score,
		"verified_areas": len(input.Areas), "expected_areas": input.ExpectedAreaCount,
	})
}

func (a *API) processPending(w http.ResponseWriter, r *http.Request) {
	if a.processor == nil {
		response.WriteError(w, r, http.StatusServiceUnavailable, "PROCESSOR_UNAVAILABLE", "reconstruction processor is unavailable", nil)
		return
	}
	if err := a.processor.ProcessPending(r.Context(), 10); err != nil {
		response.WriteError(w, r, http.StatusInternalServerError, "PROCESSING_FAILED", err.Error(), nil)
		return
	}
	response.Write(w, r, http.StatusAccepted, map[string]any{"processed": true})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain one JSON object")
	}
	return nil
}
