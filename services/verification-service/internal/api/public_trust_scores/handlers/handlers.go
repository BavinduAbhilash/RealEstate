package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/verification-service/internal/api/shared"
	logic "github.com/cryptogate/realestate/services/verification-service/internal/logic/verification"
	"net/http"
)

type Handler struct{ verification *logic.Service }

func New(s *logic.Service) *Handler { return &Handler{verification: s} }
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	item, err := h.verification.PublicTrustScore(r.Context(), r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "trust score not found")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
