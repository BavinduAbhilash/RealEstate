package handlers

import (
	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/search-service/internal/api/public_listing_search/dto"
	tasklogic "github.com/cryptogate/realestate/services/search-service/internal/logic/public_listing_search"
	"net/http"
)

type Handler struct {
	search *tasklogic.PublicListingSearchLogic
}

func New(service *tasklogic.PublicListingSearchLogic) *Handler { return &Handler{search: service} }
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	items, total, err := h.search.Listings(r.Context(), dto.Parse(r.URL.Query()))
	if err != nil {
		response.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "search failed", nil)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": total})
}
