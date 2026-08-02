package api

import (
	"net/http"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
	verificationdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_verification_leads_analytics/dto"
)

func (api *API) HandleOwnerSubmitIdentityVerification(w http.ResponseWriter, r *http.Request) {
	var input verificationdto.VerificationRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	verification, err := api.store.SubmitOwnerVerification(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, verification)
}

func (api *API) HandleOwnerVerificationStatus(w http.ResponseWriter, r *http.Request) {
	response.Write(w, r, http.StatusOK, api.store.OwnerVerificationStatus(currentPrincipal(r).UID))
}

func (api *API) HandleOwnerSubmitPropertyDocument(w http.ResponseWriter, r *http.Request) {
	var input verificationdto.DocumentRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	doc, err := api.store.SubmitPropertyDocument(currentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, doc)
}

func (api *API) HandleOwnerListPropertyDocuments(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	listing := api.store.Listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	if listing.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	items := []PropertyDocument{}
	for _, doc := range api.store.PropertyDocuments {
		if doc.PropertyID == listing.ID {
			items = append(items, *doc)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) HandleOwnerListLeads(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	items := []Lead{}
	for _, lead := range api.store.Leads {
		if lead.OwnerUserID == currentPrincipal(r).UID {
			items = append(items, *lead)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) HandleOwnerGetLead(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	lead := api.store.Leads[r.PathValue("id")]
	if lead == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "lead not found", nil)
		return
	}
	if lead.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	response.Write(w, r, http.StatusOK, lead)
}

func (api *API) HandleOwnerPatchLeadStatus(w http.ResponseWriter, r *http.Request) {
	var input verificationdto.LeadStatusRequest
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	api.store.Mu.Lock()
	defer api.store.Mu.Unlock()
	lead := api.store.Leads[r.PathValue("id")]
	if lead == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "lead not found", nil)
		return
	}
	if lead.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	lead.Status = defaultString(input.Status, lead.Status)
	lead.UpdatedAt = time.Now().UTC()
	response.Write(w, r, http.StatusOK, lead)
}

func (api *API) HandleOwnerListingAnalytics(w http.ResponseWriter, r *http.Request) {
	api.store.Mu.RLock()
	defer api.store.Mu.RUnlock()
	listing := api.store.Listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	if listing.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	stats := []DailyPropertyStats{}
	for _, item := range api.store.DailyStats {
		if item.PropertyID == listing.ID {
			stats = append(stats, *item)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"property_id": listing.ID, "daily_stats": stats})
}
