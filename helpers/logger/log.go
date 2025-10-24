package logger

import (
	"context"
	"fmt"
	"net/http"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/hlog"

	"memed/helpers/request"
)

func NewCommonLog() *CommonLog {
	return &CommonLog{}
}

func (*CommonLog) Caller(level int) string {
	return Caller(level)
}
func (*CommonLog) AddFlow(ctx context.Context, flow Flow) *Event {
	return AddFlow(ctx, flow)
}

func LogLoadingKeyError(logger *zerolog.Logger, key string, err error) {

	title := fmt.Sprintf("Error while loading `%s` key from config", key)

	logger.Info().Fields(map[string]interface{}{
		"title": title,
		"error": err.Error(),
	}).Msg("[HTTP IO]")
}

func LogRequestParameters(r *http.Request) {
	requestParameters := map[string]interface{}{}

	if reqID := request.GetReqID(r.Context()); reqID != "" {
		requestParameters["req_id"] = reqID
	}

	hlog.FromRequest(r).Info().Fields(requestParameters).Msg("request parameters")
}
