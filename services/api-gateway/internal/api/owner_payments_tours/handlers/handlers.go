package handlers

import "net/http"

type Core interface {
	HandleOwnerCreatePaymentOrder(http.ResponseWriter, *http.Request)
	HandleOwnerGetPaymentOrder(http.ResponseWriter, *http.Request)
	HandleOwnerCheckoutPaymentOrder(http.ResponseWriter, *http.Request)
	HandleOwnerPaymentOrderStatus(http.ResponseWriter, *http.Request)
	HandleOwnerInvoices(http.ResponseWriter, *http.Request)
	HandleOwnerCreateTourJob(http.ResponseWriter, *http.Request)
	HandleOwnerGetTourJob(http.ResponseWriter, *http.Request)
	HandleOwnerCancelTourJob(http.ResponseWriter, *http.Request)
	HandleOwnerPublishTour(http.ResponseWriter, *http.Request)
	HandleOwnerListTourNodes(http.ResponseWriter, *http.Request)
	HandleOwnerCreateTourNode(http.ResponseWriter, *http.Request)
	HandleOwnerPatchTourNode(http.ResponseWriter, *http.Request)
	HandleOwnerDeleteTourNode(http.ResponseWriter, *http.Request)
	HandleOwnerCreateTourEdge(http.ResponseWriter, *http.Request)
	HandleOwnerDeleteTourEdge(http.ResponseWriter, *http.Request)
}
type Handler struct{ core Core }

func New(c Core) *Handler { return &Handler{core: c} }
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCreatePaymentOrder(w, r)
}
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerGetPaymentOrder(w, r)
}
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCheckoutPaymentOrder(w, r)
}
func (h *Handler) OrderStatus(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerPaymentOrderStatus(w, r)
}
func (h *Handler) Invoices(w http.ResponseWriter, r *http.Request) { h.core.HandleOwnerInvoices(w, r) }
func (h *Handler) CreateJob(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCreateTourJob(w, r)
}
func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request) { h.core.HandleOwnerGetTourJob(w, r) }
func (h *Handler) CancelJob(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCancelTourJob(w, r)
}
func (h *Handler) PublishTour(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerPublishTour(w, r)
}
func (h *Handler) ListNodes(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerListTourNodes(w, r)
}
func (h *Handler) CreateNode(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCreateTourNode(w, r)
}
func (h *Handler) PatchNode(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerPatchTourNode(w, r)
}
func (h *Handler) DeleteNode(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerDeleteTourNode(w, r)
}
func (h *Handler) CreateEdge(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCreateTourEdge(w, r)
}
func (h *Handler) DeleteEdge(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerDeleteTourEdge(w, r)
}
