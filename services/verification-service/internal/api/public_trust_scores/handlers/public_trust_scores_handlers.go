package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/verification-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/verification-service/internal/logic/public_trust_scores"
	"net/http"
)

type Handler struct {
	verification *tasklogic.PublicTrustScoresLogic
}

func New(s *tasklogic.PublicTrustScoresLogic) *Handler { return &Handler{verification: s} }
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	item, err := h.verification.PublicTrustScore(r.Context(), r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "trust score not found")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
