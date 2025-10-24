package internal

import (
	"go.uber.org/fx"

	"memed/internal/controllers"
	"memed/internal/db"
	"memed/internal/services"
)

var Module = fx.Module("internal",
	fx.Provide(
		db.NewDBCommon,
		controllers.NewHealthController,
		services.NewSegmentationService,
		controllers.NewSegmentationController,
		services.NewCSVImportService,
		controllers.NewCSVImportController,
	),
)
