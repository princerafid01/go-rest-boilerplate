package example

import (
	middleware "boilerplate/rest/middlewares"
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager) {
	mux.Handle("GET /api/examples", manager.With(
		http.HandlerFunc(h.List),
		h.middlewares.AuthenticateJWT,
	))
	mux.Handle("POST /api/examples", manager.With(
		http.HandlerFunc(h.Create),
		h.middlewares.AuthenticateJWT,
	))
	mux.Handle("GET /api/examples/{id}", manager.With(
		http.HandlerFunc(h.Get),
		h.middlewares.AuthenticateJWT,
	))
	mux.Handle("PUT /api/examples/{id}", manager.With(
		http.HandlerFunc(h.Update),
		h.middlewares.AuthenticateJWT,
	))
	mux.Handle("DELETE /api/examples/{id}", manager.With(
		http.HandlerFunc(h.Delete),
		h.middlewares.AuthenticateJWT,
	))
}
