package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"kumabrainz/internal/core/httpx"
	logx "kumabrainz/internal/core/log"
	"kumabrainz/internal/core/security"
)

func (application *App) newRouter(appMiddlewares []func(http.Handler) http.Handler) *chi.Mux {
	middlewares := []func(http.Handler) http.Handler{
		logx.RequestIDMiddleware,
		logx.RequestLogger,
		chiMiddleware.Recoverer,
		httpx.LimitRequestBody(application.options.Configuration.Server.MaxBodyBytes),
		security.Middleware,
		security.SameOriginMiddleware,
	}

	middlewares = append(middlewares, appMiddlewares...)

	return httpx.NewRouter(middlewares...)
}
