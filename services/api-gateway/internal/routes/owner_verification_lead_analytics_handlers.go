package routes

import (
	"net/http"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
)

func (api *API) handleOwnerSubmitIdentityVerification(w http.ResponseWriter, r *http.Request) {
	var input verificationInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	verification, err := api.store.submitOwnerVerification(currentPrincipal(r).UID, input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, verification)
}

func (api *API) handleOwnerVerificationStatus(w http.ResponseWriter, r *http.Request) {
	response.Write(w, r, http.StatusOK, api.store.ownerVerificationStatus(currentPrincipal(r).UID))
}

func (api *API) handleOwnerSubmitPropertyDocument(w http.ResponseWriter, r *http.Request) {
	var input documentInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	doc, err := api.store.submitPropertyDocument(currentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, doc)
}

func (api *API) handleOwnerListPropertyDocuments(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	listing := api.store.listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	if listing.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	items := []PropertyDocument{}
	for _, doc := range api.store.propertyDocuments {
		if doc.PropertyID == listing.ID {
			items = append(items, *doc)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleOwnerListLeads(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	items := []Lead{}
	for _, lead := range api.store.leads {
		if lead.OwnerUserID == currentPrincipal(r).UID {
			items = append(items, *lead)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) handleOwnerGetLead(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	lead := api.store.leads[r.PathValue("id")]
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

func (api *API) handleOwnerPatchLeadStatus(w http.ResponseWriter, r *http.Request) {
	var input statusInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	lead := api.store.leads[r.PathValue("id")]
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

func (api *API) handleOwnerListingAnalytics(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	listing := api.store.listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	if listing.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	stats := []DailyPropertyStats{}
	for _, item := range api.store.dailyStats {
		if item.PropertyID == listing.ID {
			stats = append(stats, *item)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"property_id": listing.ID, "daily_stats": stats})
}
