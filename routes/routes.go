package routes

import (
	"context"
	"net/http"

	chi "github.com/go-chi/chi/v5"
	"go.uber.org/fx"

	"memed/internal/controllers"
)

type Params struct {
	fx.In
	Mux                 *chi.Mux
	HealthHandler       *controllers.HealthController
	SegmentationHandler *controllers.SegmentationController
	CSVImportHandler    *controllers.CSVImportController
}

func RegisterRoutes(p Params) {
	p.Mux.Route("/api/v1", func(r chi.Router) {
		r.Use(apiVersionCtx("v1"))

		r.Get("/users/{user_id}/segmentations", p.SegmentationHandler.GetByUserID)

		r.Post("/csv-imports", p.CSVImportHandler.Upload)
		r.Get("/csv-imports", p.CSVImportHandler.ListImports)
		r.Get("/csv-imports/{import_id}", p.CSVImportHandler.GetStatus)
	})

	p.Mux.Mount("/health", healthRouter(p.HealthHandler))

}

func apiVersionCtx(version string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			request = request.WithContext(context.WithValue(request.Context(), "api.version", version))
			next.ServeHTTP(writer, request)
		})
	}
}

func healthRouter(handler *controllers.HealthController) http.Handler {
	subRouter := chi.NewRouter()

	subRouter.Get("/", func(w http.ResponseWriter, r *http.Request) {
		handler.Index(w, r)
	})

	return subRouter
}
