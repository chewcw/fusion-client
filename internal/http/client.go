package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
	retryCount int
	logger     zerolog.Logger
}

type ClientOption func(*Client)

func WithRetryCount(count int) ClientOption {
	return func(c *Client) {
		c.retryCount = count
	}
}

func WithLogger(logger zerolog.Logger) ClientOption {
	return func(c *Client) {
		c.logger = logger
	}
}

func NewClient(baseURL string, timeout time.Duration, opts ...ClientOption) *Client {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}

	c := &Client{
		baseURL:    baseURL,
		httpClient: client,
		retryCount: 3,
		logger:     zerolog.Nop(),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func (c *Client) Post(ctx context.Context, endpoint string, payload interface{}, response interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	url := c.baseURL + endpoint

	var req *http.Request
	req, err = http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "fusion-client/1.0")

	return c.doWithRetry(ctx, req, response)
}

func (c *Client) doWithRetry(ctx context.Context, req *http.Request, response interface{}) error {
	var lastErr error

	for attempt := 0; attempt <= c.retryCount; attempt++ {
		if attempt > 0 {
			delay := time.Duration(attempt) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			c.logger.Info().Int("attempt", attempt).Msg("retrying request")
		}

		lastErr = c.doRequest(ctx, req, response)
		if lastErr == nil {
			return nil
		}

		if !isRetryable(lastErr) {
			return lastErr
		}
	}

	return lastErr
}

func (c *Client) doRequest(ctx context.Context, req *http.Request, response interface{}) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= http.StatusInternalServerError {
		c.logger.Error().Int("status", resp.StatusCode).Bytes("body", body).Msg("server error")
		return fmt.Errorf("server error: %d", resp.StatusCode)
	}

	if resp.StatusCode >= http.StatusBadRequest {
		c.logger.Warn().Int("status", resp.StatusCode).Bytes("body", body).Msg("client error")
		return fmt.Errorf("client error: %d", resp.StatusCode)
	}

	if response != nil {
		if err := json.Unmarshal(body, response); err != nil {
			c.logger.Error().Err(err).Bytes("body", body).Msg("failed to unmarshal response")
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	return true
}

func (c *Client) Close() {
	c.httpClient.CloseIdleConnections()
}
