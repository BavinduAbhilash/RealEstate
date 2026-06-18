package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/admin-service/internal/repository"
)

func (api *API) handleListTourJobs(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	items, err := api.repo.ListTourJobs(r.Context())
	if err != nil {
		writeRepositoryError(w, r, err, "tour job list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleGetTourJob(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	item, err := api.repo.GetTourJob(r.Context(), r.PathValue("id"))
	if err != nil {
		writeRepositoryError(w, r, err, "tour job lookup failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (api *API) handleRetryTourJob(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	item, err := api.repo.UpdateTourJobStatus(r.Context(), repository.TourJobActionInput{Actor: actor, JobID: r.PathValue("id"), Action: "retry"})
	if err != nil {
		writeRepositoryError(w, r, err, "tour job retry failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (api *API) handleCancelTourJob(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	item, err := api.repo.UpdateTourJobStatus(r.Context(), repository.TourJobActionInput{Actor: actor, JobID: r.PathValue("id"), Action: "cancel"})
	if err != nil {
		writeRepositoryError(w, r, err, "tour job cancel failed")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
