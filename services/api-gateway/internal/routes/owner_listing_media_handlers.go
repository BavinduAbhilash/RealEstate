package routes

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handleOwnerCreateListing(w http.ResponseWriter, r *http.Request) {
	var input listingInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	listing, err := api.store.createListing(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, listing)
}

func (api *API) handleOwnerListListings(w http.ResponseWriter, r *http.Request) {
	items := api.store.listOwnerListings(currentPrincipal(r).UID)
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleOwnerGetListing(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.ownerListing(currentPrincipal(r).UID, r.PathValue("id"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) handleOwnerUpdateListing(w http.ResponseWriter, r *http.Request) {
	var input listingInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	listing := api.store.listings[r.PathValue("id")]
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

func (api *API) handleOwnerSubmitListingReview(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.updateListingStatus(currentPrincipal(r).UID, r.PathValue("id"), statusPendingReview, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) handleOwnerPublishListing(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.updateListingStatus(currentPrincipal(r).UID, r.PathValue("id"), statusPublished, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) handleOwnerUnpublishListing(w http.ResponseWriter, r *http.Request) {
	listing, err := api.store.updateListingStatus(currentPrincipal(r).UID, r.PathValue("id"), statusUnpublished, "")
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (api *API) handleOwnerCreateUploadSession(w http.ResponseWriter, r *http.Request) {
	var input mediaInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	session, err := api.store.createUploadSession(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, session)
}

func (api *API) handleOwnerCreateMediaAsset(w http.ResponseWriter, r *http.Request) {
	var input mediaInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	asset, err := api.store.createMedia(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, asset)
}

func (api *API) handleOwnerCreateListingMedia(w http.ResponseWriter, r *http.Request) {
	var input mediaInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	input.PropertyID = r.PathValue("id")
	asset, err := api.store.createMedia(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, asset)
}

func (api *API) handleOwnerGetMediaAsset(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	asset := api.store.mediaAssets[r.PathValue("id")]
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
