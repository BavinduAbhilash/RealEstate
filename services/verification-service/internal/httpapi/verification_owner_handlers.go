package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/verification-service/internal/repository"
)

type identityRequest struct {
	VerificationType string `json:"verification_type"`
}

type propertyDocumentRequest struct {
	DocumentType string `json:"document_type"`
	MediaAssetID string `json:"media_asset_id"`
}

func (api *API) handleSubmitIdentity(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request identityRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	item, err := api.repo.SubmitIdentity(r.Context(), repository.IdentityVerificationInput{UserID: userID, VerificationType: request.VerificationType})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, item)
}

func (api *API) handleOwnerStatus(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	items, err := api.repo.OwnerStatus(r.Context(), userID)
	if err != nil {
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "verification status failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleSubmitPropertyDocument(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request propertyDocumentRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	doc, err := api.repo.SubmitPropertyDocument(r.Context(), repository.PropertyDocumentInput{
		OwnerUserID:  userID,
		PropertyID:   r.PathValue("id"),
		DocumentType: request.DocumentType,
		MediaAssetID: request.MediaAssetID,
	})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, doc)
}

func (api *API) handleOwnerPropertyDocuments(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromHeader(r)
	if userID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	docs, err := api.repo.OwnerPropertyDocuments(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "document list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": docs, "total": len(docs)})
}
