package api

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	listingdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_listings_media/dto"
)

func (api *API) HandleOwnerCreateListing(w http.ResponseWriter, r *http.Request) {
	var input listingdto.ListingRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	listing, err := api.store.CreateListing(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, listing)
}

func (api *API) HandleOwnerListListings(w http.ResponseWriter, r *http.Request) {
	items := api.store.ListOwnerListings(currentPrincipal(r).UID)
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) HandleOwnerGetListing(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.OwnerListing(currentPrincipal(r).UID, r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) HandleOwnerUpdateListing(w http.ResponseWriter, r *http.Request) {
	var input listingdto.ListingRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	api.store.Mu.Lock()
	defer api.store.Mu.Unlock()
	listing := api.store.Listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	if listing.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	if input.Title != "" {
		listing.Title = input.Title
	}
	if input.Description != "" {
		listing.Description = input.Description
	}
	if input.PriceLKR > 0 {
		listing.PriceLKR = input.PriceLKR
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) HandleOwnerSubmitListingReview(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.UpdateListingStatus(currentPrincipal(r).UID, r.PathValue("id"), statusPendingReview, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) HandleOwnerPublishListing(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.UpdateListingStatus(currentPrincipal(r).UID, r.PathValue("id"), statusPublished, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) HandleOwnerUnpublishListing(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.UpdateListingStatus(currentPrincipal(r).UID, r.PathValue("id"), statusUnpublished, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) HandleOwnerCreateUploadSession(w http.ResponseWriter, r *http.Request) {
	var input listingdto.MediaRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	session, err := api.store.CreateUploadSession(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, session)
}

func (api *API) HandleOwnerCreateMediaAsset(w http.ResponseWriter, r *http.Request) {
	var input listingdto.MediaRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	asset, err := api.store.CreateMedia(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, asset)
}

func (api *API) HandleOwnerCreateListingMedia(w http.ResponseWriter, r *http.Request) {
	var input listingdto.MediaRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	input.PropertyID = r.PathValue("id")
	asset, err := api.store.CreateMedia(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, asset)
}

func (api *API) HandleOwnerGetMediaAsset(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	asset := api.store.MediaAssets[r.PathValue("id")]
	if asset == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "media asset not found", nil)
		return
	}
	if asset.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"asset": asset, "signed_url": "https://storage.example.com/private/signed/" + asset.ID})
}
