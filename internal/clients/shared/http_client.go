//go:generate go run go.uber.org/mock/mockgen@latest -source=http_client.go -destination=../../mocks/http_client_mock.go -package=mocks
package shared

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"memed/helpers/logger"
)

var (
	ErrRequestFailed = fmt.Errorf("request failed")
)

type HTTPClient interface {
	Get(ctx context.Context, url string, headers map[string]string, result any) error
	Post(ctx context.Context, url string, body any, headers map[string]string, result any) error
	Put(ctx context.Context, url string, body any, headers map[string]string, result any) error
	Delete(ctx context.Context, url string, headers map[string]string, result any) error
	Do(ctx context.Context, req *http.Request) (*Response, error)
}

func NewClient(config Config) HTTPClient {
	if config.RetryConfig == nil {
		config.RetryConfig = DefaultRetryConfig()
	}

	if config.TimeoutConfig == nil {
		config.TimeoutConfig = DefaultTimeoutConfig()
	}

	transport := &http.Transport{
		ResponseHeaderTimeout: config.TimeoutConfig.ResponseTimeout,
	}

	if config.Transport != nil {
		transport = config.Transport.(*http.Transport)
	}

	httpClient := &http.Client{
		Timeout:   config.TimeoutConfig.RequestTimeout,
		Transport: transport,
	}

	return &Client{
		httpClient:    httpClient,
		baseURL:       config.BaseURL,
		headers:       config.DefaultHeaders,
		retryConfig:   config.RetryConfig,
		timeoutConfig: config.TimeoutConfig,
	}
}

func (c *Client) Get(ctx context.Context, url string, headers map[string]string, result any) error {
	resp, err := c.executeWithRetry(ctx, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.buildURL(url), nil)
		if err != nil {
			return nil, fmt.Errorf("error creating GET request: %w", err)
		}
		c.setHeaders(req, headers)
		return req, nil
	})
	if err != nil {
		return err
	}

	if !resp.IsSuccess() {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, resp.String())
	}

	if result != nil {
		if err := json.Unmarshal(resp.Body, result); err != nil {
			errMsg := fmt.Errorf("error unmarshaling response: %w", err)
			c.logError(ctx, url, http.MethodGet, errMsg, string(resp.Body))
			return errMsg
		}
	}

	return nil
}

func (c *Client) Post(ctx context.Context, url string, body any, headers map[string]string, result any) error {
	resp, err := c.executeWithRetry(ctx, func() (*http.Request, error) {
		bodyReader, err := c.prepareBody(body)
		if err != nil {
			return nil, fmt.Errorf("error preparing body: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.buildURL(url), bodyReader)
		if err != nil {
			return nil, fmt.Errorf("error creating POST request: %w", err)
		}
		c.setHeaders(req, headers)
		return req, nil
	})
	if err != nil {
		return err
	}

	if !resp.IsSuccess() {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, resp.String())
	}

	if result != nil {
		if err := json.Unmarshal(resp.Body, result); err != nil {
			errMsg := fmt.Errorf("error unmarshaling response: %w", err)
			c.logError(ctx, url, http.MethodPost, errMsg, string(resp.Body))
			return errMsg
		}
	}

	return nil
}

func (c *Client) Put(ctx context.Context, url string, body any, headers map[string]string, result any) error {
	resp, err := c.executeWithRetry(ctx, func() (*http.Request, error) {
		bodyReader, err := c.prepareBody(body)
		if err != nil {
			return nil, fmt.Errorf("error preparing body: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.buildURL(url), bodyReader)
		if err != nil {
			return nil, fmt.Errorf("error creating PUT request: %w", err)
		}
		c.setHeaders(req, headers)
		return req, nil
	})
	if err != nil {
		return err
	}

	if !resp.IsSuccess() {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, resp.String())
	}

	if result != nil {
		if err := json.Unmarshal(resp.Body, result); err != nil {
			errMsg := fmt.Errorf("error unmarshaling response: %w", err)
			c.logError(ctx, url, http.MethodPut, errMsg, string(resp.Body))
			return errMsg
		}
	}

	return nil
}

func (c *Client) Delete(ctx context.Context, url string, headers map[string]string, result any) error {
	resp, err := c.executeWithRetry(ctx, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.buildURL(url), nil)
		if err != nil {
			return nil, fmt.Errorf("error creating DELETE request: %w", err)
		}
		c.setHeaders(req, headers)
		return req, nil
	})
	if err != nil {
		return err
	}

	if !resp.IsSuccess() {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, resp.String())
	}

	if result != nil {
		if err := json.Unmarshal(resp.Body, result); err != nil {
			errMsg := fmt.Errorf("error unmarshaling response: %w", err)
			c.logError(ctx, url, http.MethodDelete, errMsg, string(resp.Body))
			return errMsg
		}
	}

	return nil
}

// Do executes the custom HTTP request and returns the response
func (c *Client) Do(ctx context.Context, req *http.Request) (*Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error during HTTP request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Body:       body,
		Headers:    resp.Header,
	}, nil
}

func (c *Client) executeWithRetry(ctx context.Context, reqBuilder func() (*http.Request, error)) (*Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.retryConfig.MaxRetries; attempt++ {
		req, err := reqBuilder()
		if err != nil {
			return nil, err
		}

		resp, err := c.Do(ctx, req)

		if err == nil && !c.shouldRetry(resp.StatusCode) {
			return resp, nil
		}

		lastErr = err
		if err == nil {
			lastErr = fmt.Errorf("failed with status code %d", resp.StatusCode)
		}

		if attempt == c.retryConfig.MaxRetries {
			break
		}

		waitTime := c.calculateWaitTime(attempt)

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(waitTime):
		}
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", c.retryConfig.MaxRetries+1, lastErr)
}

func (c *Client) shouldRetry(statusCode int) bool {
	return statusCode == http.StatusTooManyRequests || statusCode >= http.StatusInternalServerError
}

func (c *Client) calculateWaitTime(attempt int) time.Duration {
	waitTime := min(time.Duration(float64(c.retryConfig.InitialWait)*
		powFloat(c.retryConfig.Multiplier, float64(attempt))), c.retryConfig.MaxWait)

	if c.retryConfig.Jitter {
		jitter := time.Duration(float64(waitTime) * 0.1) // 10% de jitter
		waitTime += time.Duration(time.Now().UnixNano() % int64(jitter))
	}

	return waitTime
}

func powFloat(base, exp float64) float64 {
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}

func (c *Client) buildURL(endpoint string) string {
	if c.baseURL == "" {
		return endpoint
	}
	return c.baseURL + endpoint
}

func (c *Client) setHeaders(req *http.Request, headers map[string]string) {
	for key, value := range c.headers {
		req.Header.Set(key, value)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	if req.Header.Get("Content-Type") == "" && req.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
}

func (c *Client) prepareBody(body any) (io.Reader, error) {
	if body == nil {
		return nil, nil
	}

	switch v := body.(type) {
	case string:
		return bytes.NewBufferString(v), nil
	case []byte:
		return bytes.NewBuffer(v), nil
	case io.Reader:
		return v, nil
	default:
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("erro ao serializar JSON: %w", err)
		}
		return bytes.NewBuffer(jsonData), nil
	}
}

func (c *Client) logError(ctx context.Context, path, method string, err error, result any) {
	arguments := map[string]any{
		"service": c.serviceName,
		"baseURL": c.baseURL,
		"path":    path,
		"error":   err.Error(),
	}

	if result != nil {
		arguments["result"] = result
	}

	logger.AddFlow(ctx, logger.Flow{
		Message:   fmt.Sprintf("[memed][HTTP %s]", method),
		Type:      logger.FlowTypeError,
		Method:    method,
		Arguments: arguments,
	})
}
