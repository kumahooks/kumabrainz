// Package app provides the core application lifecycle: initialization, route wiring, and graceful shutdown.
package app

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"kumabrainz/internal/core/config"
	"kumabrainz/internal/core/db/dialect"
	"kumabrainz/internal/core/httpx"
)

type Options struct {
	Configuration *config.Config
	Database      *sql.DB
	Dialect       dialect.Dialect
	Middleware    []func(http.Handler) http.Handler
	Routes        []httpx.RouteRegistrar
}

type App struct {
	options Options
	runtime runtime
}

type runtime struct {
	router   *chi.Mux
	database *sql.DB
	dialect  dialect.Dialect
	logFile  io.Closer
}

// New creates an App with configured runtime dependencies.
func New(options Options) (*App, error) {
	if options.Configuration == nil {
		return nil, fmt.Errorf("[app:New] nil configuration")
	}

	if options.Database == nil {
		return nil, fmt.Errorf("[app:New] nil database")
	}

	if options.Dialect == nil {
		return nil, fmt.Errorf("[app:New] nil dialect")
	}

	return &App{
		options: options,
		runtime: runtime{
			database: options.Database,
			dialect:  options.Dialect,
		},
	}, nil
}

func (application *App) Address() string {
	return fmt.Sprintf(
		"%s:%d",
		application.options.Configuration.Server.Host,
		application.options.Configuration.Server.Port,
	)
}

func (application *App) Router() http.Handler {
	return application.runtime.router
}

func (application *App) Database() *sql.DB {
	return application.runtime.database
}

func (application *App) Dialect() dialect.Dialect {
	return application.runtime.dialect
}
