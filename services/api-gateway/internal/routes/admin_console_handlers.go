package routes

import (
	"net/http"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handleAdminListListings(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	items := []Listing{}
	for _, listing := range api.store.listings {
		items = append(items, *listing)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleAdminGetListing(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	listing := api.store.listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) handleAdminApproveListing(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.updateListingStatus("", r.PathValue("id"), statusApproved, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	api.store.mu.Lock()
	api.store.addAuditLocked(currentPrincipal(r).UID, "listing.approve", "property", listing.ID, nil)
	api.store.mu.Unlock()
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) handleAdminRejectListing(w http.ResponseWriter, r *http.Request) {
	var input rejectInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	listing, err := api.store.updateListingStatus("", r.PathValue("id"), statusRejected, input.Reason)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	api.store.mu.Lock()
	api.store.addAuditLocked(currentPrincipal(r).UID, "listing.reject", "property", listing.ID, map[string]any{"reason": input.Reason})
	api.store.mu.Unlock()
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) handleAdminListVerification(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	ownerVerifications := []OwnerVerification{}
	for _, item := range api.store.ownerVerifications {
		ownerVerifications = append(ownerVerifications, *item)
	}
	propertyDocuments := []PropertyDocument{}
	for _, item := range api.store.propertyDocuments {
		propertyDocuments = append(propertyDocuments, *item)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"owner_verifications": ownerVerifications, "property_documents": propertyDocuments})
}

func (api *API) handleAdminApproveVerification(w http.ResponseWriter, r *http.Request) {
	result, err := api.store.adminReviewVerification(currentPrincipal(r).UID, r.PathValue("id"), true, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, result)
}

func (api *API) handleAdminRejectVerification(w http.ResponseWriter, r *http.Request) {
	var input rejectInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	result, err := api.store.adminReviewVerification(currentPrincipal(r).UID, r.PathValue("id"), false, input.Reason)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, result)
}

func (api *API) handleAdminListTourJobs(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	items := []TourJob{}
	for _, job := range api.store.tourJobs {
		items = append(items, *job)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleAdminGetTourJob(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	job := api.store.tourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) handleAdminRetryTourJob(w http.ResponseWriter, r *http.Request) {
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	job := api.store.tourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	job.Status = statusTourQualityChecking
	job.UpdatedAt = time.Now().UTC()
	api.store.addAuditLocked(currentPrincipal(r).UID, "tour_job.retry", "tour_job", job.ID, nil)
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) handleAdminCancelTourJob(w http.ResponseWriter, r *http.Request) {
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	job := api.store.tourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	job.Status = statusTourCancelled
	job.UpdatedAt = time.Now().UTC()
	api.store.addAuditLocked(currentPrincipal(r).UID, "tour_job.cancel", "tour_job", job.ID, nil)
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) handleAdminListPayments(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	items := []PaymentOrder{}
	for _, order := range api.store.paymentOrders {
		items = append(items, *order)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleAdminRefundPayment(w http.ResponseWriter, r *http.Request) {
	var input refundInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	refund, err := api.store.refundPayment(currentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, refund)
}

func (api *API) handleAdminCreditOwner(w http.ResponseWriter, r *http.Request) {
	var input creditInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	credit, err := api.store.creditOwner(currentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, credit)
}

func (api *API) handleAdminAnalyticsOverview(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	overview := map[string]any{
		"listings":      len(api.store.listings),
		"published":     countListingsByStatus(api.store, statusPublished),
		"tour_jobs":     len(api.store.tourJobs),
		"payments":      len(api.store.paymentOrders),
		"leads":         len(api.store.leads),
		"events":        len(api.store.analyticsEvents),
		"notifications": len(api.store.notifications),
	}
	response.Write(w, r, http.StatusOK, overview)
}

func (api *API) handleAdminAuditLogs(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	items := []AuditLog{}
	for _, log := range api.store.auditLogs {
		items = append(items, *log)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	items := []User{}
	for _, user := range api.store.users {
		items = append(items, *user)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func countListingsByStatus(store *Store, status string) int {
	count := 0
	for _, listing := range store.listings {
		if listing.Status == status {
			count++
		}
	}
	return count
}
