package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/tour-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/public_tours"
	"net/http"
)

type Handler struct{ tours *tasklogic.PublicToursLogic }

func New(s *tasklogic.PublicToursLogic) *Handler { return &Handler{tours: s} }
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	tour, err := h.tours.GetPublishedTourBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour not ready")
		return
	}
	response.Write(w, r, http.StatusOK, tour)
}
func (h *Handler) Manifest(w http.ResponseWriter, r *http.Request) {
	tour, err := h.tours.GetPublishedTourBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour manifest not ready")
		return
	}
	response.Write(w, r, http.StatusOK, tour.Manifest)
}
