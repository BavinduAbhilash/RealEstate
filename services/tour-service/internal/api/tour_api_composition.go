package api

import (
	jobh "github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tour_jobs/handlers"
	jobr "github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tour_jobs/routes"
	ownerh "github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tours/handlers"
	ownerr "github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tours/routes"
	publich "github.com/cryptogate/realestate/services/tour-service/internal/api/public_tours/handlers"
	publicr "github.com/cryptogate/realestate/services/tour-service/internal/api/public_tours/routes"
	joblogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/owner_tour_jobs"
	ownerlogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/owner_tours"
	publiclogic "github.com/cryptogate/realestate/services/tour-service/internal/logic/public_tours"
	domain "github.com/cryptogate/realestate/services/tour-service/internal/logic/tours"
	"net/http"
)

type API struct {
	jobs   *jobh.Handler
	owner  *ownerh.Handler
	public *publich.Handler
}

func New(jobs *joblogic.OwnerTourJobsLogic, owner *ownerlogic.OwnerToursLogic, public *publiclogic.PublicToursLogic) *API {
	return &API{jobs: jobh.New(jobs), owner: ownerh.New(owner), public: publich.New(public)}
}
func ComposeTourAPISlicesFromStore(store domain.Store) *API {
	return New(joblogic.NewOwnerTourJobsLogic(store), ownerlogic.NewOwnerToursLogic(store), publiclogic.NewPublicToursLogic(store))
}
func (a *API) RegisterRoutes(m *http.ServeMux) {
	jobr.Register(m, a.jobs)
	ownerr.Register(m, a.owner)
	publicr.Register(m, a.public)
}
