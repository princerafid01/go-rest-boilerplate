package middleware

import "net/http"

type Middleware func(http.Handler) http.Handler

type Manager struct {
	globalMiddlewares []Middleware
}

func NewManger() *Manager {
	return &Manager{globalMiddlewares: make([]Middleware, 0)}
}

// Use appends global middlewares applied to every request.
func (m *Manager) Use(middlewares ...Middleware) *Manager {
	m.globalMiddlewares = append(m.globalMiddlewares, middlewares...)
	return m
}

// With wraps a handler with route-specific middlewares (applied innermost-first).
func (m *Manager) With(handler http.Handler, middlewares ...Middleware) http.Handler {
	h := handler
	for _, mw := range middlewares {
		h = mw(h)
	}
	return h
}

// WrapMux wraps the mux with all global middlewares (outermost-first).
func (m *Manager) WrapMux(handler http.Handler) http.Handler {
	h := handler
	for _, mw := range m.globalMiddlewares {
		h = mw(h)
	}
	return h
}
