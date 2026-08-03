package handlers

import (
	tasklogic "github.com/cryptogate/realestate/services/listing-service/internal/logic/public_listings"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/listing-service/internal/api/public_listings/dto"
	"github.com/cryptogate/realestate/services/listing-service/internal/api/shared"
)

type Handler struct {
	listings *tasklogic.PublicListingsLogic
}

func New(listings *tasklogic.PublicListingsLogic) *Handler {
	return &Handler{listings: listings}
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	items, err := h.listings.SearchPublished(r.Context(), dto.SearchFilters(r.URL.Query()))
	if err != nil {
		shared.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "search failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	item, err := h.listings.GetPublicBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		shared.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}
