package logger

import (
	"sync"
	"time"
)

type EventLogLevel string

var (
	EventLogLevelInfo  EventLogLevel = "INFO"
	EventLogLevelWarn  EventLogLevel = "WARNING"
	EventLogLevelError EventLogLevel = "ERROR"
)

type FlowType string

const (
	FlowTypeInfo    FlowType = "info"
	FlowTypeError   FlowType = "error"
	FlowTypeWarn    FlowType = "warn"
	FlowTypeTimeout FlowType = "timeout"
)

type Event struct {
	Timestamp      time.Time     `json:"@timestamp"`
	Level          EventLogLevel `json:"level"`
	AppName        string        `json:"app_name"`
	AppVersion     string        `json:"app_version"`
	AppEnvironment string        `json:"app_environment"`
	Verb           string        `json:"verb"`
	ResultStatus   int           `json:"resultStatus"`
	DurationMillis int           `json:"durationMillis"`
	Message        string        `json:"message"`
	Trace          Trace         `json:"trace"`
	mutex          sync.Mutex
}

type Flow struct {
	Timestamp      time.Time   `json:"timestamp"`
	Caller         string      `json:"caller"`
	URL            string      `json:"url,omitempty"`
	Method         string      `json:"method,omitempty"`
	StatusCode     int         `json:"statusCode,omitempty"`
	DurationMillis int         `json:"durationMillis,omitempty"`
	Message        string      `json:"message,omitempty"`
	Type           FlowType    `json:"type,omitempty"`
	Arguments      interface{} `json:"arguments,omitempty"`
}

type Trace struct {
	Url          string      `json:"url"`
	Pattern      string      `json:"pattern,omitempty"`
	Body         interface{} `json:"body,omitempty"`
	Response     interface{} `json:"response,omitempty"`
	Method       string      `json:"method"`
	MethodCaller string      `json:"method_caller,omitempty"`
	UserAgent    string      `json:"user_agent"`
	IPAddress    string      `json:"user_ip"`
	ReqID        string      `json:"req_id"`
	Flows        []Flow      `json:"flows"`
	StackTrace   *StackTrace `json:"stackTrace,omitempty"`
}

type StackTrace struct {
	Message string   `json:"message"`
	Stack   []string `json:"stack"`
}
