package api

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	webhookdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/payment_webhooks/dto"
	publicdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/public_visitors/dto"
)

func (api *API) HandlePublicListings(w http.ResponseWriter, r *http.Request) {
	results := api.store.SearchListings(r.URL.Query())
	response.Write(w, r, http.StatusOK, map[string]any{"items": results, "total": len(results)})
}

func (api *API) HandlePublicListingBySlug(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	listingID := api.store.ListingBySlug[slug]
	listing := api.store.Listings[listingID]
	if listing == nil || listing.Status != statusPublished {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "published listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, api.store.PublicListingDTO(listing))
}

func (api *API) HandlePublicTrustScore(w http.ResponseWriter, r *http.Request) {
	propertyID := r.PathValue("id")
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	listing := api.store.Listings[propertyID]
	if listing == nil || listing.Status != statusPublished {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "published listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, api.store.TrustScores[propertyID])
}

func (api *API) HandlePublicTour(w http.ResponseWriter, r *http.Request) {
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

func (api *API) HandlePublicTourManifest(w http.ResponseWriter, r *http.Request) {
	tour, _, ok := api.publishedTourBySlug(r.PathValue("slug"))
	if !ok {
		response.WriteError(w, r, http.StatusNotFound, "TOUR_NOT_READY", "tour manifest is not published", nil)
		return
	}
	response.Write(w, r, http.StatusOK, tour.Manifest)
}

func (api *API) publishedTourBySlug(slug string) (*Tour, *Listing, bool) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	tourID := api.store.TourBySlug[slug]
	tour := api.store.Tours[tourID]
	if tour == nil || tour.Status != statusTourPublished {
		return nil, nil, false
	}
	listing := api.store.Listings[tour.PropertyID]
	if listing == nil || listing.Status != statusPublished {
		return nil, nil, false
	}
	return tour, listing, true
}

func (api *API) HandleCreatePublicLead(w http.ResponseWriter, r *http.Request) {
	var input publicdto.LeadRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	lead, err := api.store.CreateLead(r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, lead)
}

func (api *API) HandleCreatePublicAnalyticsEvent(w http.ResponseWriter, r *http.Request) {
	var input publicdto.AnalyticsRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	event, err := api.store.CreateAnalyticsEvent(input, "", r.UserAgent())
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, event)
}

func (api *API) HandleMockPaymentWebhook(w http.ResponseWriter, r *http.Request) {
	var input webhookdto.MockRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	order, duplicate, err := api.store.CompleteMockPayment(input.OrderID, input.ProviderEventID, input.ProviderPaymentID, input.Status, input.RawPayload)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"order": order, "duplicate": duplicate})
}
