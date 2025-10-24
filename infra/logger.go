package infra

import (
	"github.com/rs/zerolog"

	"memed/helpers/environment"
	"memed/helpers/logger"
)

func NewLogger(serviceEnv environment.Environment) *zerolog.Logger {
	return logger.Config(
		"memed",
		serviceEnv,
	)
}
