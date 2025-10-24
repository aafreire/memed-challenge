package shared

import (
	"net/http"
	"time"
)

type Response struct {
	StatusCode int
	Body       []byte
	Headers    http.Header
}

type RetryConfig struct {
	MaxRetries  int
	InitialWait time.Duration
	MaxWait     time.Duration
	Multiplier  float64
	Jitter      bool
}

type TimeoutConfig struct {
	RequestTimeout  time.Duration
	ResponseTimeout time.Duration
}

type Client struct {
	httpClient    *http.Client
	baseURL       string
	serviceName   string
	headers       map[string]string
	retryConfig   *RetryConfig
	timeoutConfig *TimeoutConfig
}

type Config struct {
	BaseURL        string
	DefaultHeaders map[string]string
	Transport      http.RoundTripper
	RetryConfig    *RetryConfig
	TimeoutConfig  *TimeoutConfig
}

func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxRetries:  3,
		InitialWait: 1 * time.Second,
		MaxWait:     30 * time.Second,
		Multiplier:  2.0,
		Jitter:      true,
	}
}

func DefaultTimeoutConfig() *TimeoutConfig {
	return &TimeoutConfig{
		RequestTimeout:  30 * time.Second,
		ResponseTimeout: 20 * time.Second,
	}
}

func (r *Response) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}

func (r *Response) String() string {
	return string(r.Body)
}
