package helpers

import (
	"context"

	"memed/helpers/logger"

	"github.com/gofrs/uuid/v5"
)

func NewUUID() uuid.UUID {
	u, _ := uuid.NewV4()
	return u
}

func NewUUIDString() string {
	return NewUUID().String()
}

func UUIDFromString(str string) *uuid.UUID {
	u, err := uuid.FromString(str)

	if err != nil {
		return nil
	}

	return &u
}

func LogError(ctx context.Context, message string, err error) {
	logger.AddFlow(ctx, logger.Flow{
		Message: message,
		Type:    logger.FlowTypeError,
		Arguments: map[string]interface{}{
			"error": err.Error(),
		},
	})
}

func LogInfo(ctx context.Context, message string, info map[string]interface{}) {
	logger.AddFlow(ctx, logger.Flow{
		Message:   message,
		Type:      logger.FlowTypeInfo,
		Arguments: info,
	})
}
