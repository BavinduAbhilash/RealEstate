package handlers

import "net/http"

type Core interface {
	HandleOwnerSubmitIdentityVerification(http.ResponseWriter, *http.Request)
	HandleOwnerVerificationStatus(http.ResponseWriter, *http.Request)
	HandleOwnerSubmitPropertyDocument(http.ResponseWriter, *http.Request)
	HandleOwnerListPropertyDocuments(http.ResponseWriter, *http.Request)
	HandleOwnerListLeads(http.ResponseWriter, *http.Request)
	HandleOwnerGetLead(http.ResponseWriter, *http.Request)
	HandleOwnerPatchLeadStatus(http.ResponseWriter, *http.Request)
	HandleOwnerListingAnalytics(http.ResponseWriter, *http.Request)
}
type Handler struct{ core Core }

func New(c Core) *Handler { return &Handler{core: c} }
func (h *Handler) SubmitIdentity(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerSubmitIdentityVerification(w, r)
}
func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerVerificationStatus(w, r)
}
func (h *Handler) SubmitDocument(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerSubmitPropertyDocument(w, r)
}
func (h *Handler) Documents(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerListPropertyDocuments(w, r)
}
func (h *Handler) Leads(w http.ResponseWriter, r *http.Request) { h.core.HandleOwnerListLeads(w, r) }
func (h *Handler) Lead(w http.ResponseWriter, r *http.Request)  { h.core.HandleOwnerGetLead(w, r) }
func (h *Handler) PatchLead(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerPatchLeadStatus(w, r)
}
func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerListingAnalytics(w, r)
}
