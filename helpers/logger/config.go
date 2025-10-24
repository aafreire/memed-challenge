package logger

import (
	"net/http"
	"os"

	"github.com/rs/zerolog"

	"memed/helpers/environment"
)

var Middleware func(next http.Handler) http.Handler

var Logger *Log

func Config(appName string, env environment.Environment, clients ...Client) *zerolog.Logger {
	Logger = &Log{
		AppName:        appName,
		AppEnvironment: env.String(),
		Clients:        clients,
		PanicPrefix:    []byte(appName),
	}

	Middleware = Logger.Middleware

	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	return &logger
}
