package logger

import "context"

type CommonLog struct{}

type CommonLogger interface {
	Caller(level int) string
	AddFlow(ctx context.Context, flow Flow) *Event
}
