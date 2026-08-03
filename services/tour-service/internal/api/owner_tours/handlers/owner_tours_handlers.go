package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/tour-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/owner_tours"
	logic "github.com/cryptogate/realestate/services/tour-service/internal/logic/tours"
	"net/http"
)

type Handler struct{ tours *tasklogic.OwnerToursLogic }

func New(s *tasklogic.OwnerToursLogic) *Handler { return &Handler{tours: s} }
func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	id, ok := shared.RequireOwner(w, r)
	if !ok {
		return
	}
	tour, err := h.tours.PublishOwnerTour(r.Context(), id, r.PathValue("id"))
	if logic.IsNotFound(err) {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour not ready or not found")
		return
	}
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "could not publish tour")
		return
	}
	response.Write(w, r, http.StatusOK, tour)
}
