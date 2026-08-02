package handlers

import "net/http"

type Core interface {
	HandlePublicListings(http.ResponseWriter, *http.Request)
	HandlePublicListingBySlug(http.ResponseWriter, *http.Request)
	HandlePublicTrustScore(http.ResponseWriter, *http.Request)
	HandlePublicTour(http.ResponseWriter, *http.Request)
	HandlePublicTourManifest(http.ResponseWriter, *http.Request)
	HandleCreatePublicLead(http.ResponseWriter, *http.Request)
	HandleCreatePublicAnalyticsEvent(http.ResponseWriter, *http.Request)
}
type Handler struct{ core Core }

func New(c Core) *Handler                                          { return &Handler{core: c} }
func (h *Handler) Listings(w http.ResponseWriter, r *http.Request) { h.core.HandlePublicListings(w, r) }
func (h *Handler) Listing(w http.ResponseWriter, r *http.Request) {
	h.core.HandlePublicListingBySlug(w, r)
}
func (h *Handler) Trust(w http.ResponseWriter, r *http.Request) { h.core.HandlePublicTrustScore(w, r) }
func (h *Handler) Tour(w http.ResponseWriter, r *http.Request)  { h.core.HandlePublicTour(w, r) }
func (h *Handler) Manifest(w http.ResponseWriter, r *http.Request) {
	h.core.HandlePublicTourManifest(w, r)
}
func (h *Handler) Lead(w http.ResponseWriter, r *http.Request) { h.core.HandleCreatePublicLead(w, r) }
func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	h.core.HandleCreatePublicAnalyticsEvent(w, r)
}
