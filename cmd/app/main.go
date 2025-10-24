package main

import (
	"go.uber.org/fx"

	"memed/config"
	"memed/infra"
	"memed/internal"
	"memed/routes"
)

func main() {
	app := fx.New(
		config.Module,
		infra.Module,
		routes.Module,
		internal.Module,
	)

	app.Run()
}
