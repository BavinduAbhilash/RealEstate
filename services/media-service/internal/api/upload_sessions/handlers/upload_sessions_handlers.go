package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/media-service/internal/api/shared"
	"github.com/cryptogate/realestate/services/media-service/internal/api/upload_sessions/dto"
	tasklogic "github.com/cryptogate/realestate/services/media-service/internal/logic/upload_sessions"
	"net/http"
)

type Handler struct {
	media *tasklogic.UploadSessionsLogic
}

func New(service *tasklogic.UploadSessionsLogic) *Handler { return &Handler{media: service} }
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := shared.UserID(r)
	if userID == "" {
		shared.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request dto.CreateRequest
	if err := shared.DecodeJSON(r, &request); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	session, err := h.media.CreateUploadSession(r.Context(), request.Input(userID))
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, session)
}
