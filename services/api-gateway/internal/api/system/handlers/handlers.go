package handlers

import "net/http"

type Core interface {
	HandleHealth(http.ResponseWriter, *http.Request)
	HandleMe(http.ResponseWriter, *http.Request)
}
type Handler struct{ core Core }

func New(core Core) *Handler                                     { return &Handler{core: core} }
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) { h.core.HandleHealth(w, r) }
func (h *Handler) Me(w http.ResponseWriter, r *http.Request)     { h.core.HandleMe(w, r) }
