package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/media-service/internal/api/media_assets/dto"
	"github.com/cryptogate/realestate/services/media-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/media-service/internal/logic/media_assets"
	"net/http"
)

type Handler struct{ media *tasklogic.MediaAssetsLogic }

func New(service *tasklogic.MediaAssetsLogic) *Handler { return &Handler{media: service} }
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	var request dto.CreateRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	asset, err := h.media.CreateMediaAsset(r.Context(), request.Input(userID))
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, asset)
}
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	asset, err := h.media.GetOwnerMediaAsset(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "media asset not found")
		return
	}
	response.Write(w, r, http.StatusOK, asset)
}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := requireUser(w, r)
	if !ok {
		return
	}
	if err := h.media.DeleteOwnerMediaAsset(r.Context(), userID, r.PathValue("id")); err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "private media asset not found")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": "deleted"})
}
func requireUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID := shared.UserID(r)
	if userID == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return "", false
	}
	return userID, true
}
