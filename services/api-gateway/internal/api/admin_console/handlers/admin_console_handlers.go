package handlers

import (
	"net/http"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
	admindto "github.com/cryptogate/realestate/services/api-gateway/internal/api/admin_console/dto"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/shared"
	adminlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/admin_console"
	gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"
)

type AdminConsoleHandlers struct{ logic *adminlogic.AdminConsoleLogic }

func NewAdminConsoleHandlers(logic *adminlogic.AdminConsoleLogic) *AdminConsoleHandlers {
	return &AdminConsoleHandlers{logic: logic}
}

type Listing = gatewaylogic.Listing
type OwnerVerification = gatewaylogic.OwnerVerification
type PropertyDocument = gatewaylogic.PropertyDocument
type TourJob = gatewaylogic.TourJob
type PaymentOrder = gatewaylogic.PaymentOrder
type AuditLog = gatewaylogic.AuditLog
type User = gatewaylogic.User

const (
	statusApproved            = gatewaylogic.StatusApproved
	statusRejected            = gatewaylogic.StatusRejected
	statusPublished           = gatewaylogic.StatusPublished
	statusTourQualityChecking = gatewaylogic.StatusTourQualityChecking
	statusTourCancelled       = gatewaylogic.StatusTourCancelled
)

func (handler *AdminConsoleHandlers) Listings(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	items := []Listing{}
	for _, listing := range handler.logic.Listings {
		items = append(items, *listing)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (handler *AdminConsoleHandlers) Listing(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	listing := handler.logic.Listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (handler *AdminConsoleHandlers) ApproveListing(w http.ResponseWriter, r *http.Request) {
	listing, err := handler.logic.UpdateListingStatus("", r.PathValue("id"), statusApproved, "")
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	handler.logic.Mu.Lock()
	handler.logic.AddAuditLocked(shared.CurrentPrincipal(r).UID, "listing.approve", "property", listing.ID, nil)
	handler.logic.Mu.Unlock()
	response.Write(w, r, http.StatusOK, listing)
}

func (handler *AdminConsoleHandlers) RejectListing(w http.ResponseWriter, r *http.Request) {
	var input admindto.RejectRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	listing, err := handler.logic.UpdateListingStatus("", r.PathValue("id"), statusRejected, input.Reason)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	handler.logic.Mu.Lock()
	handler.logic.AddAuditLocked(shared.CurrentPrincipal(r).UID, "listing.reject", "property", listing.ID, map[string]any{"reason": input.Reason})
	handler.logic.Mu.Unlock()
	response.Write(w, r, http.StatusOK, listing)
}

func (handler *AdminConsoleHandlers) Verification(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	OwnerVerifications := []OwnerVerification{}
	for _, item := range handler.logic.OwnerVerifications {
		OwnerVerifications = append(OwnerVerifications, *item)
	}
	PropertyDocuments := []PropertyDocument{}
	for _, item := range handler.logic.PropertyDocuments {
		PropertyDocuments = append(PropertyDocuments, *item)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"owner_verifications": OwnerVerifications, "property_documents": PropertyDocuments})
}

func (handler *AdminConsoleHandlers) ApproveVerification(w http.ResponseWriter, r *http.Request) {
	result, err := handler.logic.AdminReviewVerification(shared.CurrentPrincipal(r).UID, r.PathValue("id"), true, "")
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, result)
}

func (handler *AdminConsoleHandlers) RejectVerification(w http.ResponseWriter, r *http.Request) {
	var input admindto.RejectRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	result, err := handler.logic.AdminReviewVerification(shared.CurrentPrincipal(r).UID, r.PathValue("id"), false, input.Reason)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, result)
}

func (handler *AdminConsoleHandlers) TourJobs(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	items := []TourJob{}
	for _, job := range handler.logic.TourJobs {
		items = append(items, *job)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (handler *AdminConsoleHandlers) TourJob(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	job := handler.logic.TourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, job)
}

func (handler *AdminConsoleHandlers) RetryTourJob(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	job := handler.logic.TourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	job.Status = statusTourQualityChecking
	job.UpdatedAt = time.Now().UTC()
	handler.logic.AddAuditLocked(shared.CurrentPrincipal(r).UID, "tour_job.retry", "tour_job", job.ID, nil)
	response.Write(w, r, http.StatusOK, job)
}

func (handler *AdminConsoleHandlers) CancelTourJob(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	job := handler.logic.TourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	job.Status = statusTourCancelled
	job.UpdatedAt = time.Now().UTC()
	handler.logic.AddAuditLocked(shared.CurrentPrincipal(r).UID, "tour_job.cancel", "tour_job", job.ID, nil)
	response.Write(w, r, http.StatusOK, job)
}

func (handler *AdminConsoleHandlers) Payments(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	items := []PaymentOrder{}
	for _, order := range handler.logic.PaymentOrders {
		items = append(items, *order)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (handler *AdminConsoleHandlers) Refund(w http.ResponseWriter, r *http.Request) {
	var input admindto.RefundRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	refund, err := handler.logic.RefundPayment(shared.CurrentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, refund)
}

func (handler *AdminConsoleHandlers) Credit(w http.ResponseWriter, r *http.Request) {
	var input admindto.CreditRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	credit, err := handler.logic.CreditOwner(shared.CurrentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, credit)
}

func (handler *AdminConsoleHandlers) Analytics(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	overview := map[string]any{
		"listings":      len(handler.logic.Listings),
		"published":     countListingsByStatus(handler.logic, statusPublished),
		"tour_jobs":     len(handler.logic.TourJobs),
		"payments":      len(handler.logic.PaymentOrders),
		"leads":         len(handler.logic.Leads),
		"events":        len(handler.logic.AnalyticsEvents),
		"notifications": len(handler.logic.Notifications),
	}
	response.Write(w, r, http.StatusOK, overview)
}

func (handler *AdminConsoleHandlers) Audit(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	items := []AuditLog{}
	for _, log := range handler.logic.AuditLogs {
		items = append(items, *log)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (handler *AdminConsoleHandlers) Users(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	items := []User{}
	for _, user := range handler.logic.Users {
		items = append(items, *user)
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func countListingsByStatus(store *adminlogic.AdminConsoleLogic, status string) int {
	count := 0
	for _, listing := range store.Listings {
		if listing.Status == status {
			count++
		}
	}
	return count
}
