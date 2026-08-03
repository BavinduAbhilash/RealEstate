package handlers

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	publicdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/public_visitors/dto"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/shared"
	gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"
	publiclogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/public_visitors"
)

type PublicVisitorsHandlers struct {
	logic *publiclogic.PublicVisitorsLogic
}

func NewPublicVisitorsHandlers(logic *publiclogic.PublicVisitorsLogic) *PublicVisitorsHandlers {
	return &PublicVisitorsHandlers{logic: logic}
}

func (handler *PublicVisitorsHandlers) Listings(w http.ResponseWriter, r *http.Request) {
	results := handler.logic.SearchListings(r.URL.Query())
	response.Write(w, r, http.StatusOK, map[string]any{"items": results, "total": len(results)})
}

func (handler *PublicVisitorsHandlers) Listing(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	listingID := handler.logic.ListingBySlug[slug]
	listing := handler.logic.Listings[listingID]
	if listing == nil || listing.Status != gatewaylogic.StatusPublished {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "published listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, handler.logic.PublicListingDTO(listing))
}

func (handler *PublicVisitorsHandlers) Trust(w http.ResponseWriter, r *http.Request) {
	propertyID := r.PathValue("id")
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	listing := handler.logic.Listings[propertyID]
	if listing == nil || listing.Status != gatewaylogic.StatusPublished {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "published listing not found", nil)
		return
	}
	response.Write(w, r, http.StatusOK, handler.logic.TrustScores[propertyID])
}

func (handler *PublicVisitorsHandlers) Tour(w http.ResponseWriter, r *http.Request) {
	tour, listing, ok := handler.publishedTourBySlug(r.PathValue("slug"))
	if !ok {
		response.WriteError(w, r, http.StatusNotFound, "TOUR_NOT_READY", "tour is not published", nil)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{
		"id": tour.ID, "slug": tour.Slug, "status": tour.Status, "property_id": listing.ID,
		"manifest": "/v1/public/tours/" + tour.Slug + "/manifest",
	})
}

func (handler *PublicVisitorsHandlers) Manifest(w http.ResponseWriter, r *http.Request) {
	tour, _, ok := handler.publishedTourBySlug(r.PathValue("slug"))
	if !ok {
		response.WriteError(w, r, http.StatusNotFound, "TOUR_NOT_READY", "tour manifest is not published", nil)
		return
	}
	response.Write(w, r, http.StatusOK, tour.Manifest)
}

func (handler *PublicVisitorsHandlers) publishedTourBySlug(slug string) (*gatewaylogic.Tour, *gatewaylogic.Listing, bool) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	tourID := handler.logic.TourBySlug[slug]
	tour := handler.logic.Tours[tourID]
	if tour == nil || tour.Status != gatewaylogic.StatusTourPublished {
		return nil, nil, false
	}
	listing := handler.logic.Listings[tour.PropertyID]
	if listing == nil || listing.Status != gatewaylogic.StatusPublished {
		return nil, nil, false
	}
	return tour, listing, true
}

func (handler *PublicVisitorsHandlers) Lead(w http.ResponseWriter, r *http.Request) {
	var input publicdto.LeadRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	lead, err := handler.logic.CreateLead(r.PathValue("id"), input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, lead)
}

func (handler *PublicVisitorsHandlers) Analytics(w http.ResponseWriter, r *http.Request) {
	var input publicdto.AnalyticsRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	event, err := handler.logic.CreateAnalyticsEvent(input, "", r.UserAgent())
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, event)
}
