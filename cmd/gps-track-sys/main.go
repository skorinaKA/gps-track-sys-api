package main

import (
	"fmt"
	"gps-track-sys-api/internal/config"
	httpserver "gps-track-sys-api/internal/http-server"
	mwLogger "gps-track-sys-api/internal/http-server/middleware/logger"
	"gps-track-sys-api/internal/lib/logger/handlers/slogpretty"
	"gps-track-sys-api/internal/lib/logger/sl"
	"gps-track-sys-api/internal/storage/pgsql"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {

	err := os.Setenv("CONFIG_PATH", "./config/local.yaml")
	if err != nil {
		log.Fatal("Can't set CONFIG_PATH")
	} // Local config path

	// Init config : cleanenv
	cfg := config.MustLoad()
	fmt.Println(cfg)

	// Init logger : slog
	logger := slogpretty.SetupLogger(cfg.Env)

	httpserver.Lg = logger

	logger.Info("Starting application", slog.String("env", cfg.Env))
	logger.Debug("Debug messages enabled")

	// Init storage : sqlite
	//storage, err := sqlite.New(cfg.StoragePath)
	//if err != nil {
	//	logger.Error("Failed to init storage", sl.Err(err))
	//	os.Exit(1)
	//}
	//_ = storage // kostyl

	// Init storage: pgsql
	storage, err := pgsql.New(cfg.PgSqlParams.FormatDSN())
	if err != nil {
		logger.Error("Failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	logger.Info("Successfully connected to db with ", slog.String("dbConnectionParams", cfg.PgSqlParams.FormatDSN()))

	httpserver.St = storage // Avoid NOT USED exception

	// Init router : chi, chi render
	router := chi.NewRouter()

	// Middleware
	router.Use(middleware.RequestID) // used for tracing
	router.Use(middleware.Logger)
	router.Use(mwLogger.New(logger))
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer) // handles panic
	router.Use(middleware.URLFormat)

	router.Get("/", httpserver.HelloWorld)
	router.Get("/bye", httpserver.GoodbyeWorld)
	router.Post("/add/device", httpserver.AddDevice)
	router.Get("/get/device", httpserver.GetDevice)
	router.Post("/add/coordinate", httpserver.AddCoordinate)
	router.Get("/get/users", httpserver.GetUsers)
	router.Post("/add/user", httpserver.AddUser)
	router.Post("/delete/user", httpserver.DeleteUser)
	router.Post("/delete/device", httpserver.DeleteDevice)
	// Run server

	logger.Info("Starting server at ", slog.String("addr", cfg.Address))

	srv := &http.Server{
		Handler:      router,
		Addr:         cfg.HTTPServer.Address,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	if err := srv.ListenAndServe(); err != nil {
		logger.Error("Failed to start HTTP Server")
	}

	logger.Error("Server stopped unexpectedly")

}
