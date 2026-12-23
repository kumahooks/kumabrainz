package main

import (
	"database/sql"
	"net/http"

	"kumabrainz/internal/app/modules/musicbrainz"
	musicbrainzrepository "kumabrainz/internal/app/repositories/musicbrainz"
	musicbrainzservice "kumabrainz/internal/app/services/musicbrainz"
	"kumabrainz/internal/core/httpx"
	"kumabrainz/internal/core/security"
)

type moduleBootstrap struct {
	middleware []func(http.Handler) http.Handler
	routes     []httpx.RouteRegistrar
}

func buildModules(appDatabase *sql.DB, token string) (moduleBootstrap, error) {
	repository := musicbrainzrepository.NewRepository(appDatabase)
	service := musicbrainzservice.NewService(repository)
	handler := musicbrainz.NewHandler(service)

	return moduleBootstrap{
		middleware: []func(http.Handler) http.Handler{
			security.RequireToken(token),
		},
		routes: []httpx.RouteRegistrar{
			musicbrainz.Routes(handler),
		},
	}, nil
}
