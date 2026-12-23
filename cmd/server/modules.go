package main

import (
	"database/sql"
	"net/http"

	"kumabrainz/internal/app/modules/musicbrainz"
	musicbrainzrepository "kumabrainz/internal/app/repositories/musicbrainz"
	musicbrainzservice "kumabrainz/internal/app/services/musicbrainz"
	"kumabrainz/internal/core/httpx"
)

type moduleBootstrap struct {
	middleware []func(http.Handler) http.Handler
	routes     []httpx.RouteRegistrar
}

func buildModules(appDatabase *sql.DB) (moduleBootstrap, error) {
	repository := musicbrainzrepository.NewRepository(appDatabase)
	service := musicbrainzservice.NewService(repository)
	handler := musicbrainz.NewHandler(service)

	return moduleBootstrap{
		middleware: []func(http.Handler) http.Handler{},
		routes: []httpx.RouteRegistrar{
			musicbrainz.Routes(handler),
		},
	}, nil
}
