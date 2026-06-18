package routes

import (
	"net/http"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
	"github.com/google/uuid"
)

func (api *API) handleOwnerCreatePaymentOrder(w http.ResponseWriter, r *http.Request) {
	var input paymentOrderInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	order, err := api.store.createPaymentOrder(currentPrincipal(r).UID, input, r.Header.Get("Idempotency-Key"))
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, order)
}

func (api *API) handleOwnerGetPaymentOrder(w http.ResponseWriter, r *http.Request) {
	order := api.ownerPaymentOrder(r, w)
	if order == nil {
		return
	}
	response.Write(w, r, http.StatusOK, order)
}

func (api *API) handleOwnerCheckoutPaymentOrder(w http.ResponseWriter, r *http.Request) {
	order := api.ownerPaymentOrder(r, w)
	if order == nil {
		return
	}
	api.store.mu.Lock()
	order.Status = statusPaymentProcessing
	order.UpdatedAt = time.Now().UTC()
	api.store.mu.Unlock()
	response.Write(w, r, http.StatusOK, map[string]any{
		"provider":          "mock",
		"provider_order_id": order.ProviderOrderID,
		"checkout_url":      "https://payments.example.com/mock-checkout/" + order.ID,
		"status":            order.Status,
	})
}

func (api *API) handleOwnerPaymentOrderStatus(w http.ResponseWriter, r *http.Request) {
	order := api.ownerPaymentOrder(r, w)
	if order == nil {
		return
	}
	response.Write(w, r, http.StatusOK, map[string]any{"id": order.ID, "status": order.Status})
}

func (api *API) handleOwnerInvoices(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	items := []Invoice{}
	for _, invoice := range api.store.invoices {
		if invoice.UserID == currentPrincipal(r).UID {
			items = append(items, *invoice)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (api *API) ownerPaymentOrder(r *http.Request, w http.ResponseWriter) *PaymentOrder {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	order := api.store.paymentOrders[r.PathValue("id")]
	if order == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "payment order not found", nil)
		return nil
	}
	if order.UserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return nil
	}
	return order
}

func (api *API) handleOwnerCreateTourJob(w http.ResponseWriter, r *http.Request) {
	var input tourJobInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	job, order, err := api.store.createTourJob(currentPrincipal(r).UID, r.PathValue("id"), input)
	if err != nil {
		writeDomainError(w, r, err)
		return
	}
	response.Write(w, r, http.StatusCreated, map[string]any{"tour_job": job, "payment_order": order})
}

func (api *API) handleOwnerGetTourJob(w http.ResponseWriter, r *http.Request) {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	job := api.store.tourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	if job.CreatedBy != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) handleOwnerCancelTourJob(w http.ResponseWriter, r *http.Request) {
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	job := api.store.tourJobs[r.PathValue("id")]
	if job == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour job not found", nil)
		return
	}
	if job.CreatedBy != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return
	}
	job.Status = statusTourCancelled
	job.UpdatedAt = time.Now().UTC()
	response.Write(w, r, http.StatusOK, job)
}

func (api *API) handleOwnerPublishTour(w http.ResponseWriter, r *http.Request) {
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	tour := api.store.tours[r.PathValue("id")]
	if tour == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour not found", nil)
		return
	}
	listing := api.store.listings[tour.PropertyID]
	if listing == nil || listing.OwnerUserID != currentPrincipal(r).UID {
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

func (api *API) handleOwnerListTourNodes(w http.ResponseWriter, r *http.Request) {
	tour := api.ownerTour(r, w)
	if tour == nil {
		return
	}
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	nodes := []TourNode{}
	for _, node := range api.store.tourNodes {
		if node.TourID == tour.ID {
			nodes = append(nodes, *node)
		}
	}
	response.Write(w, r, http.StatusOK, map[string]any{"items": nodes, "total": len(nodes)})
}

func (api *API) handleOwnerCreateTourNode(w http.ResponseWriter, r *http.Request) {
	tour := api.ownerTour(r, w)
	if tour == nil {
		return
	}
	var input tourNodeInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	now := time.Now().UTC()
	node := &TourNode{ID: uuid.NewString(), TourID: tour.ID, RoomID: input.RoomID, NodeKey: defaultString(input.NodeKey, "node_"+uuid.NewString()), PositionX: input.PositionX, PositionY: input.PositionY, PositionZ: input.PositionZ, RotationX: input.RotationX, RotationY: input.RotationY, RotationZ: input.RotationZ, ThumbnailURL: input.ThumbnailURL, SortOrder: input.SortOrder, CreatedAt: now, UpdatedAt: now}
	api.store.tourNodes[node.ID] = node
	tour.Manifest = api.store.buildManifestLocked(tour)
	response.Write(w, r, http.StatusCreated, node)
}

func (api *API) handleOwnerPatchTourNode(w http.ResponseWriter, r *http.Request) {
	tour := api.ownerTour(r, w)
	if tour == nil {
		return
	}
	var input tourNodeInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	node := api.store.tourNodes[r.PathValue("nodeId")]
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
	tour.Manifest = api.store.buildManifestLocked(tour)
	response.Write(w, r, http.StatusOK, node)
}

func (api *API) handleOwnerDeleteTourNode(w http.ResponseWriter, r *http.Request) {
	tour := api.ownerTour(r, w)
	if tour == nil {
		return
	}
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	node := api.store.tourNodes[r.PathValue("nodeId")]
	if node == nil || node.TourID != tour.ID {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour node not found", nil)
		return
	}
	delete(api.store.tourNodes, node.ID)
	tour.Manifest = api.store.buildManifestLocked(tour)
	response.Write(w, r, http.StatusOK, map[string]string{"deleted": node.ID})
}

func (api *API) handleOwnerCreateTourEdge(w http.ResponseWriter, r *http.Request) {
	tour := api.ownerTour(r, w)
	if tour == nil {
		return
	}
	var input tourEdgeInput
	if err := decodeJSON(r, &input); err != nil {
		response.WriteError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body", nil)
		return
	}
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	edge := &TourEdge{ID: uuid.NewString(), TourID: tour.ID, FromNodeID: input.FromNodeID, ToNodeID: input.ToNodeID, EdgeType: defaultString(input.EdgeType, "walk"), CreatedAt: time.Now().UTC()}
	api.store.tourEdges[edge.ID] = edge
	tour.Manifest = api.store.buildManifestLocked(tour)
	response.Write(w, r, http.StatusCreated, edge)
}

func (api *API) handleOwnerDeleteTourEdge(w http.ResponseWriter, r *http.Request) {
	tour := api.ownerTour(r, w)
	if tour == nil {
		return
	}
	api.store.mu.Lock()
	defer api.store.mu.Unlock()
	edge := api.store.tourEdges[r.PathValue("edgeId")]
	if edge == nil || edge.TourID != tour.ID {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour edge not found", nil)
		return
	}
	delete(api.store.tourEdges, edge.ID)
	tour.Manifest = api.store.buildManifestLocked(tour)
	response.Write(w, r, http.StatusOK, map[string]string{"deleted": edge.ID})
}

func (api *API) ownerTour(r *http.Request, w http.ResponseWriter) *Tour {
	api.store.mu.RLock()
	defer api.store.mu.RUnlock()
	tour := api.store.tours[r.PathValue("id")]
	if tour == nil {
		response.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "tour not found", nil)
		return nil
	}
	listing := api.store.listings[tour.PropertyID]
	if listing == nil || listing.OwnerUserID != currentPrincipal(r).UID {
		response.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "access denied", nil)
		return nil
	}
	return tour
}
