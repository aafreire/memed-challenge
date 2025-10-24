package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"memed/helpers/environment"
	"memed/helpers/request"
)

type ContextKey struct{}

type Client interface {
	Log(*Event) error
}

type Log struct {
	AppName        string
	AppEnvironment string
	PanicPrefix    []byte
	Clients        []Client
}

var CustomFlows = func(flow []Flow) []Flow { return flow }

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func (lrw *responseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (lrw *responseWriter) Write(data []byte) (int, error) {
	lrw.body.Write(data)
	return lrw.ResponseWriter.Write(data)
}

func (lrw *responseWriter) Flush() {
	flusher, ok := lrw.ResponseWriter.(http.Flusher)
	if ok {
		flusher.Flush()
	}
}

func (l *Log) Middleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}

		var (
			host         = r.Host
			requestByte  []byte
			responseByte []byte
			responseBody = map[string]interface{}{}
		)

		if !strings.Contains(r.Header.Get("Content-Type"), "form-data") {
			b, _ := io.ReadAll(r.Body)
			if len(b) > 0 {
				requestByte = b
			}
			r.Body = io.NopCloser(bytes.NewBuffer(b))
		}

		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		if l.AppEnvironment == environment.Test {
			defer func() {
				responseByte = rw.body.Bytes()
				statusCode := rw.statusCode

				log.Printf("\n\nRequestID: %s\nMethod: %s\nURL: %s\nRemoteAddr: %s\nUserAgent: %s\nStatusCode: %d\n\nREQUEST: %s\n\n",
					request.GetReqID(r.Context()), r.Method, r.URL.String(), r.RemoteAddr, r.UserAgent(), statusCode, string(requestByte))

				log.Printf("\n\nRESPONSE: %v\n\n", string(responseByte))

			}()

			event := &Event{
				AppEnvironment: l.AppEnvironment,
			}
			next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), ContextKey{}, event)))
			return
		}

		event := &Event{
			Timestamp:      start,
			Level:          EventLogLevelInfo,
			AppName:        l.AppName,
			AppVersion:     os.Getenv("COMMIT_HASH"),
			AppEnvironment: l.AppEnvironment,
			Verb:           r.Method,
			Message:        r.Method + " " + r.URL.Path,
			Trace: Trace{
				Url:     fmt.Sprintf("%s://%s%s", scheme, host, r.URL),
				Pattern: r.URL.Path,
				Body:      requestByte,
				Response:  responseBody,
				UserAgent: r.UserAgent(),
				ReqID: request.GetReqID(r.Context()),
				Flows: make([]Flow, 0),
			},
		}

		defer func() {
			end := time.Now()

			event.DurationMillis = int(end.Sub(start) / time.Millisecond)
			event.ResultStatus = rw.statusCode
			if rw.statusCode >= http.StatusBadRequest && rw.statusCode < http.StatusInternalServerError {
				event.Level = EventLogLevelWarn
			}
			if rw.statusCode >= http.StatusInternalServerError {
				event.Level = EventLogLevelError
			}

			responseByte = rw.body.Bytes()
			if len(responseByte) > 0 && (rw.statusCode >= http.StatusBadRequest) {
				event.Trace.Response = responseByte
			}

			recovered := false
			if rec := recover(); rec != nil {
				recovered = true

				event.ResultStatus = http.StatusInternalServerError
				event.Level = EventLogLevelError

				_, stack := GetStack(l.PanicPrefix)

				event.Trace.StackTrace = &StackTrace{
					Message: fmt.Sprintf("%+v", rec),
					Stack:   stack,
				}
			}

			for i := 0; i < len(event.Trace.Flows); i++ {
				newArgs := interfaceToBytes(event.Trace.Flows[i].Arguments)
				event.Trace.Flows[i].Arguments = newArgs
			}

			event.Trace.Flows = CustomFlows(event.Trace.Flows)

			StdOutLog(event)

			if l.AppEnvironment != environment.Development &&
				l.AppEnvironment != environment.Test {
				for _, client := range l.Clients {
					client := client

					if event.Trace.MethodCaller == "" && event.Verb == "" && len(event.Trace.Flows) == 0 {
						continue
					}

					go func() {
						_ = client.Log(event)
					}()
				}
			}

			if recovered {
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), ContextKey{}, event)))
	})
}

func (l *Log) BackgroundLog(w http.ResponseWriter, r *http.Request, fn func(http.ResponseWriter)) {

	start := time.Now()

	rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

	if l.AppEnvironment == environment.Test {
		defer func() {
			log.Printf("\n\nBackground\nRequestID: %s\n\n",
				request.GetReqID(r.Context()))
		}()
		fn(rw)
		return
	}

	event := &Event{
		Timestamp:      start,
		Level:          EventLogLevelInfo,
		AppName:        l.AppName,
		AppVersion:     os.Getenv("COMMIT_HASH"),
		AppEnvironment: l.AppEnvironment,
		Message: "BackgroundLog",
		Trace: Trace{
			UserAgent: r.UserAgent(),
			ReqID: request.GetReqID(r.Context()),
			Flows: make([]Flow, 0),
		},
	}

	*r = *r.WithContext(context.WithValue(r.Context(), ContextKey{}, event))

	defer func() {
		end := time.Now()

		event.DurationMillis = int(end.Sub(start) / time.Millisecond)
		event.ResultStatus = rw.statusCode

		if rec := recover(); rec != nil {

			event.ResultStatus = http.StatusInternalServerError
			event.Level = EventLogLevelError

			_, stack := GetStack(l.PanicPrefix)
			event.Trace.StackTrace = &StackTrace{
				Message: fmt.Sprintf("%+v", rec),
				Stack:   stack,
			}
		}

		for i := 0; i < len(event.Trace.Flows); i++ {
			newAgrgs := interfaceToBytes(event.Trace.Flows[i].Arguments)
			event.Trace.Flows[i].Arguments = newAgrgs
		}

		event.Message = event.Message + " " + event.Trace.Method

		StdOutLog(event)
		if l.AppEnvironment != environment.Development &&
			l.AppEnvironment != environment.Test {
			for _, client := range l.Clients {
				client := client

				go func() {
					_ = client.Log(event)
				}()
			}

		}
	}()

	fn(rw)
}

func FromContext(ctx context.Context) *Event {
	e, ok := ctx.Value(ContextKey{}).(*Event)
	if !ok {
		return &Event{}
	}
	return e
}

func AddFlow(ctx context.Context, flow Flow) *Event {

	e := FromContext(ctx)
	if flow.Caller == "" {
		flow.Caller = Caller(3)
	}

	if flow.Timestamp.IsZero() {
		flow.Timestamp = time.Now()
	}

	if flow.Type == "" {
		flow.Type = FlowTypeInfo
	}

	e.mutex.Lock()
	e.Trace.Flows = append(e.Trace.Flows, flow)
	e.mutex.Unlock()

	return e
}

func SetTraceMethod(ctx context.Context, method string) *Event {
	e := FromContext(ctx)
	e.Trace.Method = method
	e.Trace.MethodCaller = Caller(3)
	return e
}

func SetLevel(ctx context.Context, level EventLogLevel) *Event {

	e := FromContext(ctx)
	e.Level = level

	return e
}

func Caller(level int) string {
	var buf [2 << 13]byte

	runtime.Stack(buf[:], false)
	stack := bytes.SplitN(buf[:], []byte("\n"), -1)

	if level*2 < len(stack) {
		return strings.Split(strings.TrimSpace(string(stack[level*2])), " ")[0]
	}

	return ""
}

func GetStack(prefix []byte) (string, []string) {
	var buf [2 << 13]byte
	runtime.Stack(buf[:], false)

	lines := bytes.Split(debug.Stack(), []byte("\n"))
	length := len(lines) - 1/2
	stack := make([]string, 0, length)

	for i := 1; i < length; i += 2 {
		if bytes.HasPrefix(lines[i], prefix) {
			stack = append(stack, string(bytes.Split(bytes.TrimSpace(lines[i+1]), []byte(" "))[0]))
		}
	}

	return string(lines[0]), stack
}

func StdOutLog(event *Event) {
	out := os.Stdout
	if event.Level == EventLogLevelError {
		out = os.Stderr
	}

	encoder := json.NewEncoder(out)

	if os.Getenv("LOGGER_PRETTY_PRINT") == "true" {
		encoder.SetIndent(" ", " ")
	}
	encoder.Encode(event)
}

func interfaceToBytes(value interface{}) (newSource []byte) {
	switch value := value.(type) {
	case map[string]interface{}:
		newSource, _ = json.Marshal(value)
	case string:
		b := bytes.NewBufferString(value)
		newSource = b.Bytes()
	case interface{}:
		jsonTmp, _ := json.Marshal(value)
		_ = json.Unmarshal(jsonTmp, &newSource)
	}
	return
}
