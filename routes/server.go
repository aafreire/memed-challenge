package routes

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	"memed/config"
	"memed/helpers/environment"
)

type HTTPParams struct {
	fx.In

	Lifecycle fx.Lifecycle
	Logger    *zerolog.Logger
	Mux       *chi.Mux
	AppConfig *config.Config
}

func NewMux(serviceEnv environment.Environment, logger *zerolog.Logger, cfg *config.Config) *chi.Mux {
	r := chi.NewRouter()

	allowedMethods := []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodOptions,
	}

	allowedOrigins := []string{"*"}
	if serviceEnv.IsProduction() {
		allowedOrigins = []string{"https://*", "http://*"}
	}

	r.Use(cors.New(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   allowedMethods,
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"*"},
		AllowCredentials: false,
		MaxAge:           300,
	}).Handler)

	Middlewares(r, serviceEnv)

	return r
}

func StartListening(p HTTPParams) {
	addr := net.JoinHostPort("0.0.0.0", p.AppConfig.HTTP.Port)

	srv := &http.Server{
		Addr:    addr,
		Handler: p.Mux,
	}

	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			p.Logger.Info().Msgf("Starting HTTP server %s", addr)
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					p.Logger.Error().Err(err).Msgf("Error starting server: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			p.Logger.Info().Msg("Shutting down HTTP server")
			ctxShutdown, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			return srv.Shutdown(ctxShutdown)
		},
	})
}
