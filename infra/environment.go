package infra

import (
	"memed/config"
	"memed/helpers/environment"
)

func NewEnvironment(cfg *config.Config) environment.Environment {
	return environment.FromString(cfg.App.Environment)
}
