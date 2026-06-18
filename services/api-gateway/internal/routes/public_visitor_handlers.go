package routes

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handlePublicListings(w http.ResponseWriter, r *http.Request) {
	results := api.store.searchListings(r.URL.Query())
	response.Write(w, r, http.StatusOK, map[string]any{"items": results, "total": len(results)})
}

func (api *API) handlePublicListingBySlug(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	listingID := api.store.listingBySlug[slug]
	listing := api.store.listings[listingID]
	if listing == nil || listing.Status != statusPublished {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "published listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, api.store.publicListingDTO(listing))
}

func (api *API) handlePublicTrustScore(w http.ResponseWriter, r *http.Request) {
	propertyID := r.PathValue("id")
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	listing := api.store.listings[propertyID]
	if listing == nil || listing.Status != statusPublished {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "published listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, api.store.trustScores[propertyID])
}

func (api *API) handlePublicTour(w http.ResponseWriter, r *http.Request) {
	tour, listing, ok := api.publishedTourBySlug(r.PathValue("slug"))
	if !ok {
		response.WriteError(w, r, http.StatusNotFound, "TOUR_NOT_READY", "tour is not published", nil)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{
		"id":          tour.ID,
		"slug":        tour.Slug,
		"status":      tour.Status,
		"property_id": listing.ID,
		"manifest":    "/v1/public/tours/" + tour.Slug + "/manifest",
	})
}

func (api *API) handlePublicTourManifest(w http.ResponseWriter, r *http.Request) {
	tour, _, ok := api.publishedTourBySlug(r.PathValue("slug"))
	if !ok {
		response.WriteError(w, r, http.StatusNotFound, "TOUR_NOT_READY", "tour manifest is not published", nil)
		return
	}
	response.Write(w, r, http.StatusOK, tour.Manifest)
}

func (api *API) publishedTourBySlug(slug string) (*Tour, *Listing, bool) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	tourID := api.store.tourBySlug[slug]
	tour := api.store.tours[tourID]
	if tour == nil || tour.Status != statusTourPublished {
		return nil, nil, false
	}
	listing := api.store.listings[tour.PropertyID]
	if listing == nil || listing.Status != statusPublished {
		return nil, nil, false
	}
	return tour, listing, true
}

func (api *API) handleCreatePublicLead(w http.ResponseWriter, r *http.Request) {
	var input leadInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	lead, err := api.store.createLead(r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, lead)
}

func (api *API) handleCreatePublicAnalyticsEvent(w http.ResponseWriter, r *http.Request) {
	var input analyticsInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	event, err := api.store.createAnalyticsEvent(input, "", r.UserAgent())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, event)
}

func (api *API) handleMockPaymentWebhook(w http.ResponseWriter, r *http.Request) {
	var input webhookInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	order, duplicate, err := api.store.completeMockPayment(input.OrderID, input.ProviderEventID, input.ProviderPaymentID, input.Status, input.RawPayload)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"order": order, "duplicate": duplicate})
}
