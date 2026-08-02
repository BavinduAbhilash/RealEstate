package api

import (
	"net/http"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
	admindto "github.com/cryptogate/realestate/services/api-gateway/internal/api/admin_console/dto"
)

func (api *API) HandleAdminListListings(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	items := []Listing{}
	for _, listing := range api.store.Listings {
		items = append(items, *listing)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) HandleAdminGetListing(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	listing := api.store.Listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) HandleAdminApproveListing(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.UpdateListingStatus("", r.PathValue("id"), statusApproved, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	api.store.Mu.Lock()
	api.store.AddAuditLocked(currentPrincipal(r).UID, "listing.approve", "property", listing.ID, nil)
	api.store.Mu.Unlock()
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) HandleAdminRejectListing(w http.ResponseWriter, r *http.Request) {
	var input admindto.RejectRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	listing, err := api.store.UpdateListingStatus("", r.PathValue("id"), statusRejected, input.Reason)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	api.store.Mu.Lock()
	api.store.AddAuditLocked(currentPrincipal(r).UID, "listing.reject", "property", listing.ID, map[string]any{"reason": input.Reason})
	api.store.Mu.Unlock()
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) HandleAdminListVerification(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	OwnerVerifications := []OwnerVerification{}
	for _, item := range api.store.OwnerVerifications {
		OwnerVerifications = append(OwnerVerifications, *item)
	}
	PropertyDocuments := []PropertyDocument{}
	for _, item := range api.store.PropertyDocuments {
		PropertyDocuments = append(PropertyDocuments, *item)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"owner_verifications": OwnerVerifications, "property_documents": PropertyDocuments})
}

func (api *API) HandleAdminApproveVerification(w http.ResponseWriter, r *http.Request) {
	result, err := api.store.AdminReviewVerification(currentPrincipal(r).UID, r.PathValue("id"), true, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, result)
}

func (api *API) HandleAdminRejectVerification(w http.ResponseWriter, r *http.Request) {
	var input admindto.RejectRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	result, err := api.store.AdminReviewVerification(currentPrincipal(r).UID, r.PathValue("id"), false, input.Reason)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, result)
}

func (api *API) HandleAdminListTourJobs(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	items := []TourJob{}
	for _, job := range api.store.TourJobs {
		items = append(items, *job)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) HandleAdminGetTourJob(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	job := api.store.TourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) HandleAdminRetryTourJob(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.Lock()
	defer api.store.Mu.Unlock()
	job := api.store.TourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	job.Status = statusTourQualityChecking
	job.UpdatedAt = time.Now().UTC()
	api.store.AddAuditLocked(currentPrincipal(r).UID, "tour_job.retry", "tour_job", job.ID, nil)
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) HandleAdminCancelTourJob(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.Lock()
	defer api.store.Mu.Unlock()
	job := api.store.TourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	job.Status = statusTourCancelled
	job.UpdatedAt = time.Now().UTC()
	api.store.AddAuditLocked(currentPrincipal(r).UID, "tour_job.cancel", "tour_job", job.ID, nil)
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) HandleAdminListPayments(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	items := []PaymentOrder{}
	for _, order := range api.store.PaymentOrders {
		items = append(items, *order)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) HandleAdminRefundPayment(w http.ResponseWriter, r *http.Request) {
	var input admindto.RefundRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	refund, err := api.store.RefundPayment(currentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, refund)
}

func (api *API) HandleAdminCreditOwner(w http.ResponseWriter, r *http.Request) {
	var input admindto.CreditRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	credit, err := api.store.CreditOwner(currentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, credit)
}

func (api *API) HandleAdminAnalyticsOverview(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	overview := map[string]any{
		"listings":      len(api.store.Listings),
		"published":     countListingsByStatus(api.store, statusPublished),
		"tour_jobs":     len(api.store.TourJobs),
		"payments":      len(api.store.PaymentOrders),
		"leads":         len(api.store.Leads),
		"events":        len(api.store.AnalyticsEvents),
		"notifications": len(api.store.Notifications),
	}
	response.Write(w, r, http.StatusOK, overview)
}

func (api *API) HandleAdminAuditLogs(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	items := []AuditLog{}
	for _, log := range api.store.AuditLogs {
		items = append(items, *log)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) HandleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	items := []User{}
	for _, user := range api.store.Users {
		items = append(items, *user)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func countListingsByStatus(store *Store, status string) int {
	count := 0
	for _, listing := range store.Listings {
		if listing.Status == status {
			count++
		}
	}
	return count
}
