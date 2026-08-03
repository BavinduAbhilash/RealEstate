package handlers

import (
	"net/http"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
	verificationdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_verification_leads_analytics/dto"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/shared"
	gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"
	verificationlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_verification_leads_analytics"
)

type OwnerVerificationLeadsAnalyticsHandlers struct {
	logic *verificationlogic.OwnerVerificationLeadsAnalyticsLogic
}

func NewOwnerVerificationLeadsAnalyticsHandlers(logic *verificationlogic.OwnerVerificationLeadsAnalyticsLogic) *OwnerVerificationLeadsAnalyticsHandlers {
	return &OwnerVerificationLeadsAnalyticsHandlers{logic: logic}
}

type PropertyDocument = gatewaylogic.PropertyDocument
type Lead = gatewaylogic.Lead
type DailyPropertyStats = gatewaylogic.DailyPropertyStats

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func (handler *OwnerVerificationLeadsAnalyticsHandlers) SubmitIdentity(w http.ResponseWriter, r *http.Request) {
	var input verificationdto.VerificationRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	verification, err := handler.logic.SubmitOwnerVerification(shared.CurrentPrincipal(r).UID, input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, verification)
}

func (handler *OwnerVerificationLeadsAnalyticsHandlers) Status(w http.ResponseWriter, r *http.Request) {
	response.Write(w, r, http.StatusOK, handler.logic.OwnerVerificationStatus(shared.CurrentPrincipal(r).UID))
}

func (handler *OwnerVerificationLeadsAnalyticsHandlers) SubmitDocument(w http.ResponseWriter, r *http.Request) {
	var input verificationdto.DocumentRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	doc, err := handler.logic.SubmitPropertyDocument(shared.CurrentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, doc)
}

func (handler *OwnerVerificationLeadsAnalyticsHandlers) Documents(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	listing := handler.logic.Listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	if listing.OwnerUserID != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	items := []PropertyDocument{}
	for _, doc := range handler.logic.PropertyDocuments {
		if doc.PropertyID == listing.ID {
			items = append(items, *doc)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (handler *OwnerVerificationLeadsAnalyticsHandlers) Leads(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	items := []Lead{}
	for _, lead := range handler.logic.Leads {
		if lead.OwnerUserID == shared.CurrentPrincipal(r).UID {
			items = append(items, *lead)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (handler *OwnerVerificationLeadsAnalyticsHandlers) Lead(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	lead := handler.logic.Leads[r.PathValue("id")]
	if lead == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "lead not found", nil)
		return
	}
	if lead.OwnerUserID != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	response.Write(w, r, http.StatusOK, lead)
}

func (handler *OwnerVerificationLeadsAnalyticsHandlers) PatchLead(w http.ResponseWriter, r *http.Request) {
	var input verificationdto.LeadStatusRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	lead := handler.logic.Leads[r.PathValue("id")]
	if lead == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "lead not found", nil)
		return
	}
	if lead.OwnerUserID != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	lead.Status = defaultString(input.Status, lead.Status)
	lead.UpdatedAt = time.Now().UTC()
	response.Write(w, r, http.StatusOK, lead)
}

func (handler *OwnerVerificationLeadsAnalyticsHandlers) Analytics(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	listing := handler.logic.Listings[r.PathValue("id")]
	if listing == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "listing not found", nil)
		return
	}
	if listing.OwnerUserID != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	stats := []DailyPropertyStats{}
	for _, item := range handler.logic.DailyStats {
		if item.PropertyID == listing.ID {
			stats = append(stats, *item)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"property_id": listing.ID, "daily_stats": stats})
}
