package routes

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"

	"memed/helpers/environment"
	"memed/helpers/logger"
	"memed/helpers/request"
)

func Middlewares(r *chi.Mux, serviceEnv environment.Environment) {
	r.Use(request.RequestID)
	r.Use(logger.Middleware)
	r.Use(Recovery())
	r.Use(middleware.NoCache)
	r.Use(render.SetContentType(render.ContentTypeJSON))
	r.Use(SetUTCServerTimeHeader)
}

func Recovery() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {

			defer func() {
				if rvr := recover(); rvr != nil && rvr != http.ErrAbortHandler {

					logEntry := middleware.GetLogEntry(r)
					if logEntry != nil {
						logEntry.Panic(rvr, debug.Stack())
					} else {
						middleware.PrintPrettyStack(rvr)
					}

					w.WriteHeader(http.StatusInternalServerError)
				}

			}()

			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}

func SetUTCServerTimeHeader(next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("UTC-Server-time", fmt.Sprintf("%v", time.Now().UTC().Unix()))
		next.ServeHTTP(w, r)
	}
	return http.HandlerFunc(fn)
}
