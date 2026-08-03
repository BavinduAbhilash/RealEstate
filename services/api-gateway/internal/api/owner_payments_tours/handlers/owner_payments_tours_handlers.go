package handlers

import (
	"net/http"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
	paymentdto "github.com/cryptogate/realestate/services/api-gateway/internal/api/owner_payments_tours/dto"
	"github.com/cryptogate/realestate/services/api-gateway/internal/api/shared"
	gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"
	paymentlogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/owner_payments_tours"
	"github.com/google/uuid"
)

type OwnerPaymentsToursHandlers struct {
	logic *paymentlogic.OwnerPaymentsToursLogic
}

func NewOwnerPaymentsToursHandlers(logic *paymentlogic.OwnerPaymentsToursLogic) *OwnerPaymentsToursHandlers {
	return &OwnerPaymentsToursHandlers{logic: logic}
}

type Invoice = gatewaylogic.Invoice
type PaymentOrder = gatewaylogic.PaymentOrder
type Tour = gatewaylogic.Tour
type TourNode = gatewaylogic.TourNode
type TourEdge = gatewaylogic.TourEdge

const (
	statusPaymentProcessing = gatewaylogic.StatusPaymentProcessing
	statusTourPublished     = gatewaylogic.StatusTourPublished
	statusTourCancelled     = gatewaylogic.StatusTourCancelled
)

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func (handler *OwnerPaymentsToursHandlers) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var input paymentdto.PaymentOrderRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	order, err := handler.logic.CreatePaymentOrder(shared.CurrentPrincipal(r).UID, input, r.Header.Get("Idempotency-Key"))
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, order)
}

func (handler *OwnerPaymentsToursHandlers) GetOrder(w http.ResponseWriter, r *http.Request) {
	order := handler.ownerPaymentOrder(r, w)
	if order == nil {
		return
	}
	response.Write(w, r, http.StatusOK, order)
}

func (handler *OwnerPaymentsToursHandlers) Checkout(w http.ResponseWriter, r *http.Request) {
	order := handler.ownerPaymentOrder(r, w)
	if order == nil {
		return
	}
	handler.logic.Mu.Lock()
	order.Status = statusPaymentProcessing
	order.UpdatedAt = time.Now().UTC()
	handler.logic.Mu.Unlock()
	response.Write(w, r, http.StatusOK, map[string]any{
		"provider":          "mock",
		"provider_order_id": order.ProviderOrderID,
		"checkout_url":      "https://payments.example.com/mock-checkout/" + order.ID,
		"status":            order.Status,
	})
}

func (handler *OwnerPaymentsToursHandlers) OrderStatus(w http.ResponseWriter, r *http.Request) {
	order := handler.ownerPaymentOrder(r, w)
	if order == nil {
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"id": order.ID, "status": order.Status})
}

func (handler *OwnerPaymentsToursHandlers) Invoices(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	items := []Invoice{}
	for _, invoice := range handler.logic.Invoices {
		if invoice.UserID == shared.CurrentPrincipal(r).UID {
			items = append(items, *invoice)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (handler *OwnerPaymentsToursHandlers) ownerPaymentOrder(r *http.Request, w http.ResponseWriter) *PaymentOrder {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	order := handler.logic.PaymentOrders[r.PathValue("id")]
	if order == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "payment order not found", nil)
		return nil
	}
	if order.UserID != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return nil
	}
	return order
}

func (handler *OwnerPaymentsToursHandlers) CreateJob(w http.ResponseWriter, r *http.Request) {
	var input paymentdto.TourJobRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	job, order, err := handler.logic.CreateTourJob(shared.CurrentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		shared.WriteDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, map[string]any{"tour_job": job, "payment_order": order})
}

func (handler *OwnerPaymentsToursHandlers) GetJob(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	job := handler.logic.TourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	if job.CreatedBy != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	response.Write(w, r, http.StatusOK, job)
}

func (handler *OwnerPaymentsToursHandlers) CancelJob(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	job := handler.logic.TourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	if job.CreatedBy != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	job.Status = statusTourCancelled
	job.UpdatedAt = time.Now().UTC()
	response.Write(w, r, http.StatusOK, job)
}

func (handler *OwnerPaymentsToursHandlers) PublishTour(w http.ResponseWriter, r *http.Request) {
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	tour := handler.logic.Tours[r.PathValue("id")]
	if tour == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour not found", nil)
		return
	}
	listing := handler.logic.Listings[tour.PropertyID]
	if listing == nil || listing.OwnerUserID != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	now := time.Now().UTC()
	tour.Status = statusTourPublished
	tour.PublishedAt = &now
	tour.UpdatedAt = now
	listing.AITourAvailable = true
	response.Write(w, r, http.StatusOK, tour)
}

func (handler *OwnerPaymentsToursHandlers) ListNodes(w http.ResponseWriter, r *http.Request) {
	tour := handler.ownerTour(r, w)
	if tour == nil {
		return
	}
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	nodes := []TourNode{}
	for _, node := range handler.logic.TourNodes {
		if node.TourID == tour.ID {
			nodes = append(nodes, *node)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": nodes, "total": len(nodes)})
}

func (handler *OwnerPaymentsToursHandlers) CreateNode(w http.ResponseWriter, r *http.Request) {
	tour := handler.ownerTour(r, w)
	if tour == nil {
		return
	}
	var input paymentdto.TourNodeRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	now := time.Now().UTC()
	node := &TourNode{ID: uuid.NewString(), TourID: tour.ID, RoomID: input.RoomID, NodeKey: defaultString(input.NodeKey, "node_"+uuid.NewString()), PositionX: input.PositionX, PositionY: input.PositionY, PositionZ: input.PositionZ, RotationX: input.RotationX, RotationY: input.RotationY, RotationZ: input.RotationZ, ThumbnailURL: input.ThumbnailURL, SortOrder: input.SortOrder, CreatedAt: now, UpdatedAt: now}
	handler.logic.TourNodes[node.ID] = node
	tour.Manifest = handler.logic.BuildManifestLocked(tour)
	response.Write(w, r, http.StatusCreated, node)
}

func (handler *OwnerPaymentsToursHandlers) PatchNode(w http.ResponseWriter, r *http.Request) {
	tour := handler.ownerTour(r, w)
	if tour == nil {
		return
	}
	var input paymentdto.TourNodeRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	node := handler.logic.TourNodes[r.PathValue("nodeId")]
	if node == nil || node.TourID != tour.ID {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour node not found", nil)
		return
	}
	node.PositionX = input.PositionX
	node.PositionY = input.PositionY
	node.PositionZ = input.PositionZ
	node.RotationX = input.RotationX
	node.RotationY = input.RotationY
	node.RotationZ = input.RotationZ
	node.UpdatedAt = time.Now().UTC()
	tour.Manifest = handler.logic.BuildManifestLocked(tour)
	response.Write(w, r, http.StatusOK, node)
}

func (handler *OwnerPaymentsToursHandlers) DeleteNode(w http.ResponseWriter, r *http.Request) {
	tour := handler.ownerTour(r, w)
	if tour == nil {
		return
	}
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	node := handler.logic.TourNodes[r.PathValue("nodeId")]
	if node == nil || node.TourID != tour.ID {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour node not found", nil)
		return
	}
	delete(handler.logic.TourNodes, node.ID)
	tour.Manifest = handler.logic.BuildManifestLocked(tour)
	response.Write(w, r, http.StatusOK, map[string]string{"deleted": node.ID})
}

func (handler *OwnerPaymentsToursHandlers) CreateEdge(w http.ResponseWriter, r *http.Request) {
	tour := handler.ownerTour(r, w)
	if tour == nil {
		return
	}
	var input paymentdto.TourEdgeRequest
	if err := shared.DecodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	edge := &TourEdge{ID: uuid.NewString(), TourID: tour.ID, FromNodeID: input.FromNodeID, ToNodeID: input.ToNodeID, EdgeType: defaultString(input.EdgeType, "walk"), CreatedAt: time.Now().UTC()}
	handler.logic.TourEdges[edge.ID] = edge
	tour.Manifest = handler.logic.BuildManifestLocked(tour)
	response.Write(w, r, http.StatusCreated, edge)
}

func (handler *OwnerPaymentsToursHandlers) DeleteEdge(w http.ResponseWriter, r *http.Request) {
	tour := handler.ownerTour(r, w)
	if tour == nil {
		return
	}
	handler.logic.Mu.Lock()
	defer handler.logic.Mu.Unlock()
	edge := handler.logic.TourEdges[r.PathValue("edgeId")]
	if edge == nil || edge.TourID != tour.ID {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour edge not found", nil)
		return
	}
	delete(handler.logic.TourEdges, edge.ID)
	tour.Manifest = handler.logic.BuildManifestLocked(tour)
	response.Write(w, r, http.StatusOK, map[string]string{"deleted": edge.ID})
}

func (handler *OwnerPaymentsToursHandlers) ownerTour(r *http.Request, w http.ResponseWriter) *Tour {
	handler.logic.Mu.RLock()
	defer handler.logic.Mu.RUnlock()
	tour := handler.logic.Tours[r.PathValue("id")]
	if tour == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour not found", nil)
		return nil
	}
	listing := handler.logic.Listings[tour.PropertyID]
	if listing == nil || listing.OwnerUserID != shared.CurrentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return nil
	}
	return tour
}
