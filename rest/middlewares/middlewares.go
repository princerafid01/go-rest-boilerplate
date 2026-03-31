package middleware

import "boilerplate/config"

// Middlewares holds config-aware middlewares (e.g. JWT auth).
type Middlewares struct {
	cnf *config.Config
}

func NewMiddlewares(cnf *config.Config) *Middlewares {
	return &Middlewares{cnf: cnf}
}
