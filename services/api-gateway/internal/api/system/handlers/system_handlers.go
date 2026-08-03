package handlers

import (
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/shared"
	systemdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/system/dto"
	systemlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/system"
)

type SystemHandlers struct{ logic *systemlogic.SystemLogic }

func NewSystemHandlers(logic *systemlogic.SystemLogic) *SystemHandlers {
	return &SystemHandlers{logic: logic}
}

func (handler *SystemHandlers) Health(w http.ResponseWriter, r *http.Request) {
	response.Write(w, r, http.StatusOK, systemdto.HealthResponse{Service: "api-gateway", Status: "ok"})
}

func (handler *SystemHandlers) Me(w http.ResponseWriter, r *http.Request) {
	response.Write(w, r, http.StatusOK, shared.CurrentPrincipal(r))
}
