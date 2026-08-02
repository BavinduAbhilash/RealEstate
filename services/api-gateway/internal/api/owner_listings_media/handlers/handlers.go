package handlers

import "net/http"

type Core interface {
	HandleOwnerCreateListing(http.ResponseWriter, *http.Request)
	HandleOwnerListListings(http.ResponseWriter, *http.Request)
	HandleOwnerGetListing(http.ResponseWriter, *http.Request)
	HandleOwnerUpdateListing(http.ResponseWriter, *http.Request)
	HandleOwnerSubmitListingReview(http.ResponseWriter, *http.Request)
	HandleOwnerPublishListing(http.ResponseWriter, *http.Request)
	HandleOwnerUnpublishListing(http.ResponseWriter, *http.Request)
	HandleOwnerCreateUploadSession(http.ResponseWriter, *http.Request)
	HandleOwnerCreateMediaAsset(http.ResponseWriter, *http.Request)
	HandleOwnerCreateListingMedia(http.ResponseWriter, *http.Request)
	HandleOwnerGetMediaAsset(http.ResponseWriter, *http.Request)
}
type Handler struct{ core Core }

func New(c Core) *Handler { return &Handler{core: c} }
func (h *Handler) CreateListing(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCreateListing(w, r)
}
func (h *Handler) ListListings(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerListListings(w, r)
}
func (h *Handler) GetListing(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerGetListing(w, r)
}
func (h *Handler) UpdateListing(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerUpdateListing(w, r)
}
func (h *Handler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerSubmitListingReview(w, r)
}
func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerPublishListing(w, r)
}
func (h *Handler) Unpublish(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerUnpublishListing(w, r)
}
func (h *Handler) UploadSession(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCreateUploadSession(w, r)
}
func (h *Handler) CreateAsset(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCreateMediaAsset(w, r)
}
func (h *Handler) AttachMedia(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerCreateListingMedia(w, r)
}
func (h *Handler) GetAsset(w http.ResponseWriter, r *http.Request) {
	h.core.HandleOwnerGetMediaAsset(w, r)
}
