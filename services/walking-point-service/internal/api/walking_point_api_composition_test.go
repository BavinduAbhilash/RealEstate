package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	repository "github.com/cryptogate/realestate/services/walking-point-service/internal/logic/tourgraph"
)

type fakeWalkingRepository struct {
	ownerID       string
	tourID        string
	nodeID        string
	edgeID        string
	createNode    repository.CreateTourNodeInput
	updateNode    repository.UpdateTourNodeInput
	createEdge    repository.CreateTourEdgeInput
	deleteNodeHit bool
	deleteEdgeHit bool
}

func (f *fakeWalkingRepository) ListOwnerTourGraph(ctx context.Context, ownerUserID string, tourID string) (*repository.TourGraph, error) {
	f.ownerID = ownerUserID
	f.tourID = tourID
	return &repository.TourGraph{TourID: tourID, Nodes: []repository.TourNode{{ID: "node-1", TourID: tourID, NodeKey: "entrance"}}}, nil
}

func (f *fakeWalkingRepository) CreateOwnerTourNode(ctx context.Context, input repository.CreateTourNodeInput) (*repository.TourNode, error) {
	f.createNode = input
	return &repository.TourNode{ID: "node-1", TourID: input.TourID, NodeKey: input.NodeKey, PositionX: input.PositionX}, nil
}

func (f *fakeWalkingRepository) UpdateOwnerTourNode(ctx context.Context, input repository.UpdateTourNodeInput) (*repository.TourNode, error) {
	f.updateNode = input
	return &repository.TourNode{ID: input.NodeID, TourID: input.TourID, NodeKey: "updated"}, nil
}

func (f *fakeWalkingRepository) DeleteOwnerTourNode(ctx context.Context, ownerUserID string, tourID string, nodeID string) error {
	f.ownerID = ownerUserID
	f.tourID = tourID
	f.nodeID = nodeID
	f.deleteNodeHit = true
	return nil
}

func (f *fakeWalkingRepository) CreateOwnerTourEdge(ctx context.Context, input repository.CreateTourEdgeInput) (*repository.TourEdge, error) {
	f.createEdge = input
	return &repository.TourEdge{ID: "edge-1", TourID: input.TourID, FromNodeID: input.FromNodeID, ToNodeID: input.ToNodeID, EdgeType: input.EdgeType}, nil
}

func (f *fakeWalkingRepository) DeleteOwnerTourEdge(ctx context.Context, ownerUserID string, tourID string, edgeID string) error {
	f.ownerID = ownerUserID
	f.tourID = tourID
	f.edgeID = edgeID
	f.deleteEdgeHit = true
	return nil
}

func TestOwnerTourNodeRoutesUseOwnerHeaderAndVectors(t *testing.T) {
	repo := &fakeWalkingRepository{}
	mux := http.NewServeMux()
	ComposeWalkingPointAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/owner/tours/tour-1/nodes", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.ownerID != "owner-1" || repo.tourID != "tour-1" {
		t.Fatalf("list call = %s/%s", repo.ownerID, repo.tourID)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/owner/tours/tour-1/nodes", strings.NewReader(`{"node_key":"entrance","position":[1,2,3],"rotation":[0,90,0]}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.createNode.OwnerUserID != "owner-1" || repo.createNode.TourID != "tour-1" || repo.createNode.PositionX != 1 || repo.createNode.RotationY != 90 {
		t.Fatalf("create node = %#v", repo.createNode)
	}

	req = httptest.NewRequest(http.MethodPatch, "/v1/owner/tours/tour-1/nodes/node-1", strings.NewReader(`{"position":[0,1.6,2]}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("patch status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.updateNode.NodeID != "node-1" || repo.updateNode.PositionX == nil || *repo.updateNode.PositionX != 0 {
		t.Fatalf("update node = %#v", repo.updateNode)
	}
}

func TestOwnerTourEdgeRoutesUseOwnerHeader(t *testing.T) {
	repo := &fakeWalkingRepository{}
	mux := http.NewServeMux()
	ComposeWalkingPointAPISlicesFromStore(repo).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/owner/tours/tour-1/edges", strings.NewReader(`{"from_node_id":"node-1","to_node_id":"node-2"}`))
	req.Header.Set("X-User-ID", "owner-1")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create edge status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if repo.createEdge.OwnerUserID != "owner-1" || repo.createEdge.TourID != "tour-1" || repo.createEdge.FromNodeID != "node-1" {
		t.Fatalf("create edge = %#v", repo.createEdge)
	}

	req = httptest.NewRequest(http.MethodDelete, "/v1/owner/tours/tour-1/edges/edge-1", nil)
	req.Header.Set("X-User-ID", "owner-1")
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("delete edge status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if !repo.deleteEdgeHit || repo.edgeID != "edge-1" {
		t.Fatalf("delete edge = hit:%v id:%s", repo.deleteEdgeHit, repo.edgeID)
	}
}
