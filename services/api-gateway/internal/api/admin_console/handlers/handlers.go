package handlers

import "net/http"

type Core interface {
	HandleAdminListListings(http.ResponseWriter, *http.Request)
	HandleAdminGetListing(http.ResponseWriter, *http.Request)
	HandleAdminApproveListing(http.ResponseWriter, *http.Request)
	HandleAdminRejectListing(http.ResponseWriter, *http.Request)
	HandleAdminListVerification(http.ResponseWriter, *http.Request)
	HandleAdminApproveVerification(http.ResponseWriter, *http.Request)
	HandleAdminRejectVerification(http.ResponseWriter, *http.Request)
	HandleAdminListTourJobs(http.ResponseWriter, *http.Request)
	HandleAdminGetTourJob(http.ResponseWriter, *http.Request)
	HandleAdminRetryTourJob(http.ResponseWriter, *http.Request)
	HandleAdminCancelTourJob(http.ResponseWriter, *http.Request)
	HandleAdminListPayments(http.ResponseWriter, *http.Request)
	HandleAdminRefundPayment(http.ResponseWriter, *http.Request)
	HandleAdminCreditOwner(http.ResponseWriter, *http.Request)
	HandleAdminAnalyticsOverview(http.ResponseWriter, *http.Request)
	HandleAdminAuditLogs(http.ResponseWriter, *http.Request)
	HandleAdminListUsers(http.ResponseWriter, *http.Request)
}
type Handler struct{ core Core }

func New(c Core) *Handler { return &Handler{core: c} }
func (h *Handler) Listings(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminListListings(w, r)
}
func (h *Handler) Listing(w http.ResponseWriter, r *http.Request) { h.core.HandleAdminGetListing(w, r) }
func (h *Handler) ApproveListing(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminApproveListing(w, r)
}
func (h *Handler) RejectListing(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminRejectListing(w, r)
}
func (h *Handler) Verification(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminListVerification(w, r)
}
func (h *Handler) ApproveVerification(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminApproveVerification(w, r)
}
func (h *Handler) RejectVerification(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminRejectVerification(w, r)
}
func (h *Handler) TourJobs(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminListTourJobs(w, r)
}
func (h *Handler) TourJob(w http.ResponseWriter, r *http.Request) { h.core.HandleAdminGetTourJob(w, r) }
func (h *Handler) RetryTourJob(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminRetryTourJob(w, r)
}
func (h *Handler) CancelTourJob(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminCancelTourJob(w, r)
}
func (h *Handler) Payments(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminListPayments(w, r)
}
func (h *Handler) Refund(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminRefundPayment(w, r)
}
func (h *Handler) Credit(w http.ResponseWriter, r *http.Request) { h.core.HandleAdminCreditOwner(w, r) }
func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	h.core.HandleAdminAnalyticsOverview(w, r)
}
func (h *Handler) Audit(w http.ResponseWriter, r *http.Request) { h.core.HandleAdminAuditLogs(w, r) }
func (h *Handler) Users(w http.ResponseWriter, r *http.Request) { h.core.HandleAdminListUsers(w, r) }
