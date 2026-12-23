package main

import (
	"log"
	"log/slog"
	"os"

	"kumabrainz/internal/core/app"
	"kumabrainz/internal/core/config"
	"kumabrainz/internal/core/security"
)

func main() {
	configuration, err := config.Load()
	if err != nil {
		log.Fatalf("[server:main] load config: %v", err)
	}

	token, err := security.LoadToken(configuration.Server.Auth.TokenFile)
	if err != nil {
		log.Fatalf("[server:main] load token: %v", err)
	}

	appDatabase, appDialect, err := openAppDatabase(configuration)
	if err != nil {
		log.Fatalf("[server:main] open database: %v", err)
	}

	modules, err := buildModules(appDatabase, token)
	if err != nil {
		log.Fatalf("[server:main] build modules: %v", err)
	}

	application, err := app.New(app.Options{
		Configuration: configuration,
		Database:      appDatabase,
		Dialect:       appDialect,
		Middleware:    modules.middleware,
		Routes:        modules.routes,
	})
	if err != nil {
		log.Fatalf("[server:main] create app: %v", err)
	}

	if err = application.Initialize(); err != nil {
		log.Fatalf("[server:main] initialize app: %v", err)
	}

	if err = application.Start(application.Address()); err != nil {
		slog.Error("start app", slog.String("caller", "server:main"), slog.Any("err", err))
		os.Exit(1)
	}
}
