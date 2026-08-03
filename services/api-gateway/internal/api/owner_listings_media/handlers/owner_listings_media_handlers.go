package handlers

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	listingdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_listings_media/dto"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/shared"
	gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"
	listinglogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_listings_media"
)

type OwnerListingsMediaHandlers struct {
	logic *listinglogic.OwnerListingsMediaLogic
}

func NewOwnerListingsMediaHandlers(logic *listinglogic.OwnerListingsMediaLogic) *OwnerListingsMediaHandlers {
	return &OwnerListingsMediaHandlers{logic: logic}
}

const (
	statusPendingReview = gatewaylogic.StatusPendingReview
	statusPublished     = gatewaylogic.StatusPublished
	statusUnpublished   = gatewaylogic.StatusUnpublished
)

func (handler *OwnerListingsMediaHandlers) CreateListing(w http.ResponseWriter, r *http.Request) {
	var input listingdto.ListingRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	listing, err := handler.logic.CreateListing(shared.CurrentPrincipal(r).UID, input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, listing)
}

func (handler *OwnerListingsMediaHandlers) ListListings(w http.ResponseWriter, r *http.Request) {
	items := handler.logic.ListOwnerListings(shared.CurrentPrincipal(r).UID)
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (handler *OwnerListingsMediaHandlers) GetListing(w http.ResponseWriter, r *http.Request) {
	listing, err := handler.logic.OwnerListing(shared.CurrentPrincipal(r).UID, r.PathValue("id"))
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (handler *OwnerListingsMediaHandlers) UpdateListing(w http.ResponseWriter, r *http.Request) {
	var input listingdto.ListingRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	listing := handler.logic.Listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	if listing.OwnerUserID != shared.CurrentPrincipal(r).UID {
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

func (handler *OwnerListingsMediaHandlers) SubmitReview(w http.ResponseWriter, r *http.Request) {
	listing, err := handler.logic.UpdateListingStatus(shared.CurrentPrincipal(r).UID, r.PathValue("id"), statusPendingReview, "")
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (handler *OwnerListingsMediaHandlers) Publish(w http.ResponseWriter, r *http.Request) {
	listing, err := handler.logic.UpdateListingStatus(shared.CurrentPrincipal(r).UID, r.PathValue("id"), statusPublished, "")
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (handler *OwnerListingsMediaHandlers) Unpublish(w http.ResponseWriter, r *http.Request) {
	listing, err := handler.logic.UpdateListingStatus(shared.CurrentPrincipal(r).UID, r.PathValue("id"), statusUnpublished, "")
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusOK, listing)
}

func (handler *OwnerListingsMediaHandlers) UploadSession(w http.ResponseWriter, r *http.Request) {
	var input listingdto.MediaRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	session, err := handler.logic.CreateUploadSession(shared.CurrentPrincipal(r).UID, input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, session)
}

func (handler *OwnerListingsMediaHandlers) CreateAsset(w http.ResponseWriter, r *http.Request) {
	var input listingdto.MediaRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	asset, err := handler.logic.CreateMedia(shared.CurrentPrincipal(r).UID, input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, asset)
}

func (handler *OwnerListingsMediaHandlers) AttachMedia(w http.ResponseWriter, r *http.Request) {
	var input listingdto.MediaRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	input.PropertyID = r.PathValue("id")
	asset, err := handler.logic.CreateMedia(shared.CurrentPrincipal(r).UID, input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, asset)
}

func (handler *OwnerListingsMediaHandlers) GetAsset(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	asset := handler.logic.MediaAssets[r.PathValue("id")]
	if asset == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "media asset not found", nil)
		return
	}
	if asset.OwnerUserID != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"asset": asset, "signed_url": "https://storage.example.com/private/signed/" + asset.ID})
}
