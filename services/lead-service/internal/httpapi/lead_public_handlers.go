package httpapi

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/lead-service/internal/repository"
)

type anonymousLeadRequest struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Message   string `json:"message"`
	VisitorID string `json:"visitor_id"`
	Source    string `json:"source"`
}

func (api *API) handleCreateAnonymousLead(w http.ResponseWriter, r *http.Request) {
	var request anonymousLeadRequest
	if err := decodeJSON(r, &request); err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	lead, err := api.repo.CreateAnonymousLead(r.Context(), repository.AnonymousLeadInput{
		PropertyID: r.PathValue("id"),
		VisitorID:  request.VisitorID,
		Name:       request.Name,
		Email:      request.Email,
		Phone:      request.Phone,
		Message:    request.Message,
		Source:     request.Source,
	})
	if err != nil {
		writeServiceError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	response.Write(w, r, http.StatusCreated, lead)
}
