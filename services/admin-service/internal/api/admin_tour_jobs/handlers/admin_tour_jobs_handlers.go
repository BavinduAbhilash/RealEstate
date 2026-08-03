package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/admin_tour_jobs/dto"
	"github.com/cryptogate/realestate/services/admin-service/internal/api/shared"
	logic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin"
	tasklogic "github.com/cryptogate/realestate/services/admin-service/internal/logic/admin_tour_jobs"
	"net/http"
)

type Handler struct{ admin *tasklogic.AdminTourJobsLogic }

func New(s *tasklogic.AdminTourJobsLogic) *Handler { return &Handler{admin: s} }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if _, ok := shared.RequireAdmin(w, r); !ok {
		return
	}
	items, err := h.admin.ListTourJobs(r.Context())
	if err != nil {
		shared.WriteStoreError(w, r, err, "tour job list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	if _, ok := shared.RequireAdmin(w, r); !ok {
		return
	}
	item, err := h.admin.GetTourJob(r.Context(), r.PathValue("id"))
	if err != nil {
		shared.WriteStoreError(w, r, err, "tour job lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
func (h *Handler) Retry(w http.ResponseWriter, r *http.Request) {
	h.action(w, r, string(dto.ActionRetry), "tour job retry failed")
}
func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	h.action(w, r, string(dto.ActionCancel), "tour job cancel failed")
}
func (h *Handler) action(w http.ResponseWriter, r *http.Request, action, fallback string) {
	actor, ok := shared.RequireAdmin(w, r)
	if !ok {
		return
	}
	item, err := h.admin.UpdateTourJobStatus(r.Context(), logic.TourJobActionInput{Actor: actor, JobID: r.PathValue("id"), Action: action})
	if err != nil {
		shared.WriteStoreError(w, r, err, fallback)
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
