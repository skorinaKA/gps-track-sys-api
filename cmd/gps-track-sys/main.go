package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gps-track-sys-api/internal/config"
	mwLogger "gps-track-sys-api/internal/http-server/middleware/logger"
	"gps-track-sys-api/internal/lib/logger/handlers/slogpretty"
	"gps-track-sys-api/internal/lib/logger/sl"
	"gps-track-sys-api/internal/storage/pgsql"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

var (
	get string
)

// type Coordinate struct {
// 	Latitude  float32
// 	Longitude float32
// }

// type RequestCoordinates struct {
// 	DeviceID    string `json:"device_id"`
// 	Coordinates struct {
// 		Latitude  float64 `json:"latitude"`
// 		Longitude float64 `json:"longitude"`
// 	} `json:"coordinates"`
// }

func main() {

	err := os.Setenv("CONFIG_PATH", "../../config/local.yaml")
	if err != nil {
		log.Fatal("Can't set CONFIG_PATH")
	} // Local config path

	// Init config : cleanenv
	cfg := config.MustLoad()
	fmt.Println(cfg)

	// Init logger : slog
	logger := setupLogger(cfg.Env)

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

	_ = storage // Avoid NOT USED exception

	// Init router : chi, chi render
	router := chi.NewRouter()

	// Middleware
	router.Use(middleware.RequestID) // used for tracing
	router.Use(middleware.Logger)
	router.Use(mwLogger.New(logger))
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer) // handles panic
	router.Use(middleware.URLFormat)

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})

	router.Get("/bye", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Goodbye World!"))
	})

	router.Get("/add/device", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Test pgsql!"))
		err := storage.AddDevice("Device1", "Test", "adffef2f-b51c-4ade-9360-478efcb7fb0f")
		if err != nil {
			logger.Error(err.Error())
		}
	})

	router.Get("/get/device", func(w http.ResponseWriter, r *http.Request) {
		// w.Write([]byte("get/device!\n"))
		w.Header().Set("Access-Control-Allow-Origin", "*")
		var b bytes.Buffer
		var t []pgsql.Device
		err := storage.GetDevice(&t)
		fmt.Println(t)
		if err != nil {
			logger.Error(err.Error())
		}
		if err != nil {
			panic(err)
		}
		enc := json.NewEncoder(&b)
		err1 := enc.Encode(t)
		if err1 != nil {
			logger.Error(err1.Error())
		}

		w.Write([]byte(b.Bytes()))
	})

	router.Post("/add/coordinate", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("TESTING")
		var t pgsql.RequestCoordinates
		log.Println(r.Body)
		err := json.NewDecoder(r.Body).Decode(&t)
		if err != nil {
			panic(err)
		}
		log.Println(t.DeviceID)
		log.Println(t.Coordinates.Latitude)
		log.Println(t.Coordinates.Longitude)
		fmt.Println(time.Now().String())
		w.Write([]byte("Add new coordinaate: " + t.DeviceID))
		get = time.Now().String()
		storage.AddCoordinate(t, get)
		if err != nil {
			logger.Error(err.Error())
		}
	})

	router.Get("/get/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		var b bytes.Buffer
		var t []pgsql.User
		err := storage.GetUsers(&t)
		fmt.Println(t)
		if err != nil {
			logger.Error(err.Error())
		}
		if err != nil {
			panic(err)
		}
		enc := json.NewEncoder(&b)
		err1 := enc.Encode(t)
		if err1 != nil {
			logger.Error(err1.Error())
		}
		w.Write([]byte(b.Bytes()))
	})

	router.Post("/add/user", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		var t pgsql.User
		log.Println(r.Body)
		err := json.NewDecoder(r.Body).Decode(&t)
		if err != nil {
			panic(err)
		}
		log.Println(t.Login)
		log.Println(t.Name)
		fmt.Println(time.Now().String())
		w.Write([]byte("Add new user: " + t.Login))
		get = time.Now().String()
		storage.AddUser(t)
		if err != nil {
			logger.Error(err.Error())
		}
	})

	router.Post("/delete/user", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		var t pgsql.DeleteRequest
		log.Println(r.Body)
		err := json.NewDecoder(r.Body).Decode(&t)
		if err != nil {
			panic(err)
		}
		w.Write([]byte("Delete User: " + strconv.Itoa(t.Id)))
		storage.DeleteUser(t.Id)
		if err != nil {
			logger.Error(err.Error())
		}
	})


	router.Post("/delete/device", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		var t pgsql.DeleteRequest
		log.Println(r.Body)
		err := json.NewDecoder(r.Body).Decode(&t)
		if err != nil {
			panic(err)
		}
		w.Write([]byte("Delete Device: " + strconv.Itoa(t.Id)))
		storage.DeleteDevice(t.Id)
		if err != nil {
			logger.Error(err.Error())
		}
	})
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

func setupLogger(env string) *slog.Logger {
	var logger *slog.Logger

	switch env {
	case envLocal:
		logger = setupPrettySlog()
	case envDev:
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return logger
}

func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}
