package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/listing-service/internal/repository"
)

type createListingRequest struct {
	Slug                      string                    `json:"slug"`
	Title                     string                    `json:"title"`
	Description               string                    `json:"description"`
	PropertyType              string                    `json:"property_type"`
	SaleOrRent                string                    `json:"sale_or_rent"`
	PriceLKR                  float64                   `json:"price_lkr"`
	Bedrooms                  int                       `json:"bedrooms"`
	Bathrooms                 int                       `json:"bathrooms"`
	FloorAreaSQFT             float64                   `json:"floor_area_sqft"`
	LandSizePerches           float64                   `json:"land_size_perches"`
	Floors                    int                       `json:"floors"`
	ParkingSpaces             int                       `json:"parking_spaces"`
	FurnishedStatus           string                    `json:"furnished_status"`
	Country                   string                    `json:"country"`
	Province                  string                    `json:"province"`
	District                  string                    `json:"district"`
	City                      string                    `json:"city"`
	Area                      string                    `json:"area"`
	AddressPrivate            string                    `json:"address_private"`
	LatitudePrivate           float64                   `json:"latitude_private"`
	LongitudePrivate          float64                   `json:"longitude_private"`
	LatitudePublic            float64                   `json:"latitude_public"`
	LongitudePublic           float64                   `json:"longitude_public"`
	LocationPrivacy           string                    `json:"location_privacy"`
	ExactLocationRevealPolicy string                    `json:"exact_location_reveal_policy"`
	Features                  []repository.FeatureInput `json:"features"`
	FeatureMap                map[string]string         `json:"feature_map"`
}

type updateListingRequest struct {
	Title           *string  `json:"title"`
	Description     *string  `json:"description"`
	PropertyType    *string  `json:"property_type"`
	SaleOrRent      *string  `json:"sale_or_rent"`
	PriceLKR        *float64 `json:"price_lkr"`
	Bedrooms        *int     `json:"bedrooms"`
	Bathrooms       *int     `json:"bathrooms"`
	FloorAreaSQFT   *float64 `json:"floor_area_sqft"`
	LandSizePerches *float64 `json:"land_size_perches"`
}

func (api *API) handleOwnerCreateListing(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request createListingRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	features := request.Features
	for key, value := range request.FeatureMap {
		features = append(features, repository.FeatureInput{Key: key, Value: value})
	}
	property, err := api.repo.CreateProperty(r.Context(), repository.CreatePropertyInput{
		OwnerUserID:               ownerID,
		Slug:                      request.Slug,
		Title:                     request.Title,
		Description:               request.Description,
		PropertyType:              request.PropertyType,
		SaleOrRent:                request.SaleOrRent,
		PriceLKR:                  request.PriceLKR,
		Bedrooms:                  request.Bedrooms,
		Bathrooms:                 request.Bathrooms,
		FloorAreaSQFT:             request.FloorAreaSQFT,
		LandSizePerches:           request.LandSizePerches,
		Floors:                    request.Floors,
		ParkingSpaces:             request.ParkingSpaces,
		FurnishedStatus:           request.FurnishedStatus,
		Country:                   request.Country,
		Province:                  request.Province,
		District:                  request.District,
		City:                      request.City,
		Area:                      request.Area,
		AddressPrivate:            request.AddressPrivate,
		LatitudePrivate:           request.LatitudePrivate,
		LongitudePrivate:          request.LongitudePrivate,
		LatitudePublic:            request.LatitudePublic,
		LongitudePublic:           request.LongitudePublic,
		LocationPrivacy:           request.LocationPrivacy,
		ExactLocationRevealPolicy: request.ExactLocationRevealPolicy,
		Features:                  features,
	})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, property)
}

func (api *API) handleOwnerListListings(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	items, err := api.repo.ListOwnerProperties(r.Context(), ownerID)
	if err != nil {
		writeServiceError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "listing list failed")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleOwnerGetListing(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	item, err := api.repo.GetOwnerProperty(r.Context(), ownerID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (api *API) handleOwnerUpdateListing(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	var request updateListingRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	item, err := api.repo.UpdateOwnerProperty(r.Context(), ownerID, r.PathValue("id"), repository.UpdatePropertyInput{
		Title:           request.Title,
		Description:     request.Description,
		PropertyType:    request.PropertyType,
		SaleOrRent:      request.SaleOrRent,
		PriceLKR:        request.PriceLKR,
		Bedrooms:        request.Bedrooms,
		Bathrooms:       request.Bathrooms,
		FloorAreaSQFT:   request.FloorAreaSQFT,
		LandSizePerches: request.LandSizePerches,
	})
	if err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "editable listing not found")
		return
	}
	response.Write(w, r, http.StatusOK, item)
}

func (api *API) handleOwnerDeleteDraftListing(w http.ResponseWriter, r *http.Request) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	if err := api.repo.DeleteDraftProperty(r.Context(), ownerID, r.PathValue("id")); err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "draft listing not found")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": "deleted"})
}

func (api *API) handleOwnerSubmitReview(w http.ResponseWriter, r *http.Request) {
	api.updateOwnerListingStatus(w, r, "pending_review")
}

func (api *API) handleOwnerPublishListing(w http.ResponseWriter, r *http.Request) {
	api.updateOwnerListingStatus(w, r, "published")
}

func (api *API) handleOwnerUnpublishListing(w http.ResponseWriter, r *http.Request) {
	api.updateOwnerListingStatus(w, r, "unpublished")
}

func (api *API) updateOwnerListingStatus(w http.ResponseWriter, r *http.Request, status string) {
	ownerID := userIDFromHeader(r)
	if ownerID == "" {
		writeServiceError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "X-User-ID header required")
		return
	}
	if err := api.repo.UpdateOwnerStatus(r.Context(), ownerID, r.PathValue("id"), status); err != nil {
		writeServiceError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found for owner")
		return
	}
	response.Write(w, r, http.StatusOK, map[string]string{"id": r.PathValue("id"), "status": status})
}
