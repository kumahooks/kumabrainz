// Package httpx provides HTTP primitives: chi-based routing and request helpers.
package httpx

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Router is the route surface exposed to app-local modules.
type Router interface {
	Get(pattern string, handlerFunc http.HandlerFunc)
	Post(pattern string, handlerFunc http.HandlerFunc)
	Patch(pattern string, handlerFunc http.HandlerFunc)
	Delete(pattern string, handlerFunc http.HandlerFunc)
	Head(pattern string, handlerFunc http.HandlerFunc)
	Handle(pattern string, handler http.Handler)
	Use(middlewares ...func(http.Handler) http.Handler)
}

// RouteRegistrar is a function that registers routes on a chi.Router. Each module exposes a Routes function returning
// this type so that route paths are owned by the module rather than the central wiring layer.
type RouteRegistrar = func(chi.Router)

// NewRouter creates a Chi router and applies global middleware.
func NewRouter(middlewares ...func(http.Handler) http.Handler) *chi.Mux {
	router := chi.NewRouter()
	router.Use(middlewares...)

	return router
}

// RegisterRoutes delegates all page routes to the provided registrars. Each module registers its own paths via Routes.
func RegisterRoutes(router chi.Router, registrars ...RouteRegistrar) {
	for _, register := range registrars {
		register(router)
	}
}
