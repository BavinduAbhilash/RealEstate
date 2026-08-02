package api

import (
	jobh "github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tour_jobs/handlers"
	jobr "github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tour_jobs/routes"
	ownerh "github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tours/handlers"
	ownerr "github.com/cryptogate/realestate/services/tour-service/internal/api/owner_tours/routes"
	publich "github.com/cryptogate/realestate/services/tour-service/internal/api/public_tours/handlers"
	publicr "github.com/cryptogate/realestate/services/tour-service/internal/api/public_tours/routes"
	logic "github.com/cryptogate/realestate/services/tour-service/internal/logic/tours"
	"net/http"
)

type API struct {
	jobs   *jobh.Handler
	owner  *ownerh.Handler
	public *publich.Handler
}

func New(store logic.Store) *API {
	s := logic.NewService(store)
	return &API{jobs: jobh.New(s), owner: ownerh.New(s), public: publich.New(s)}
}
func (a *API) RegisterRoutes(m *http.ServeMux) {
	jobr.Register(m, a.jobs)
	ownerr.Register(m, a.owner)
	publicr.Register(m, a.public)
}
