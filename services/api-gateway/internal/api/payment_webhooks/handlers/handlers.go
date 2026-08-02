package handlers

import "net/http"

type Core interface {
	HandleMockPaymentWebhook(http.ResponseWriter, *http.Request)
}
type Handler struct{ core Core }

func New(c Core) *Handler                                      { return &Handler{core: c} }
func (h *Handler) Mock(w http.ResponseWriter, r *http.Request) { h.core.HandleMockPaymentWebhook(w, r) }
