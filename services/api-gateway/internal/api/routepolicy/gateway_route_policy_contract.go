package routepolicy

import (
	"net/http"
	"time"
)

type AuthMode string

const (
	AuthPublic AuthMode = "public"
	AuthAny    AuthMode = "authenticated"
	AuthOwner  AuthMode = "owner"
	AuthAdmin  AuthMode = "admin"
)

type TrafficClass string

const (
	TrafficUnmetered   TrafficClass = "unmetered"
	TrafficHealth      TrafficClass = "health"
	TrafficPublicRead  TrafficClass = "public-read"
	TrafficPublicWrite TrafficClass = "public-write"
	TrafficOwnerRead   TrafficClass = "owner-read"
	TrafficOwnerWrite  TrafficClass = "owner-write"
	TrafficCompute     TrafficClass = "compute"
	TrafficPayment     TrafficClass = "payment"
	TrafficWebhook     TrafficClass = "webhook"
	TrafficAdminRead   TrafficClass = "admin-read"
	TrafficAdminWrite  TrafficClass = "admin-write"
)

type Route struct {
	Name                string
	Method              string
	Path                string
	OwnerService        string
	Auth                AuthMode
	TrafficClass        TrafficClass
	Timeout             time.Duration
	MaxBodyBytes        int64
	CacheControl        string
	IdempotencyRequired bool
	Handler             http.Handler
}

func New(name, method, path, owner string, auth AuthMode, traffic TrafficClass, handler http.HandlerFunc) Route {
	maxBody := int64(0)
	if method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions {
		maxBody = 1 << 20
	}
	return Route{Name: name, Method: method, Path: path, OwnerService: owner, Auth: auth, TrafficClass: traffic, Timeout: Timeout(traffic), MaxBodyBytes: maxBody, Handler: handler}
}

func Timeout(traffic TrafficClass) time.Duration {
	switch traffic {
	case TrafficHealth:
		return time.Second
	case TrafficCompute, TrafficPayment, TrafficWebhook:
		return 10 * time.Second
	case TrafficPublicWrite, TrafficOwnerWrite, TrafficAdminWrite:
		return 5 * time.Second
	default:
		return 3 * time.Second
	}
}
