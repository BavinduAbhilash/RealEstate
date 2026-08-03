package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tour_jobs/dto"
	"github.com/cryptogate/realestate/services/tour-service/internal/api/shared"
	tasklogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/owner_tour_jobs"
	"net/http"
)

type Handler struct{ tours *tasklogic.OwnerTourJobsLogic }

func New(s *tasklogic.OwnerTourJobsLogic) *Handler { return &Handler{tours: s} }
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	id, ok := shared.RequireOwner(w, r)
	if !ok {
		return
	}
	var req dto.CreateRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	job, err := h.tours.CreateTourJob(r.Context(), req.Input(id, r.PathValue("id")))
	if err != nil {
		shared.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, job)
}
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	id, ok := shared.RequireOwner(w, r)
	if !ok {
		return
	}
	job, err := h.tours.GetOwnerTourJob(r.Context(), id, r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found")
		return
	}
	response.Write(w, r, http.StatusOK, job)
}
func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, ok := shared.RequireOwner(w, r)
	if !ok {
		return
	}
	job, err := h.tours.CancelOwnerTourJob(r.Context(), id, r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "cancellable tour job not found")
		return
	}
	response.Write(w, r, http.StatusOK, job)
}
