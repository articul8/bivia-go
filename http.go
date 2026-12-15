package bivia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxRetryAfterDelay = 60 * time.Second

// doRequest sends an HTTP request and decodes the JSON response into T.
func doRequest[T any](c *Client, ctx context.Context, method, path string, body any) (T, error) {
	var zero T
	var lastErr error
	attempts := 1 + c.maxRetries

	for attempt := 0; attempt < attempts; attempt++ {
		result, retry, err := doOnce[T](c, ctx, method, path, body)
		if err == nil {
			return result, nil
		}
		lastErr = err
		if !retry || attempt >= attempts-1 {
			return zero, err
		}

		delay := retryDelay(attempt, err)

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return zero, ctx.Err()
		case <-timer.C:
		}
	}

	return zero, lastErr
}

func doOnce[T any](c *Client, ctx context.Context, method, path string, body any) (T, bool, error) {
	var zero T

	// Build request
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return zero, false, fmt.Errorf("bivia: failed to marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return zero, false, fmt.Errorf("bivia: failed to create request: %w", err)
	}

	for k, v := range c.defaultHeaders {
		req.Header.Set(k, v)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return zero, false, ctx.Err()
		}
		// Timeout and connection errors are retryable
		return zero, true, fmt.Errorf("bivia: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, false, fmt.Errorf("bivia: failed to read response: %w", err)
	}

	// Success
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		var result T
		if err := json.Unmarshal(respBody, &result); err != nil {
			return zero, false, fmt.Errorf("bivia: failed to decode response: %w", err)
		}
		return result, false, nil
	}

	apiErr, retryable := parseAPIError(resp, respBody)
	return zero, retryable, apiErr
}

// parseAPIError builds an *APIError from a non-2xx/3xx HTTP response and reports whether it is retryable.
func parseAPIError(resp *http.Response, respBody []byte) (*APIError, bool) {
	apiErr := &APIError{
		Status:     resp.StatusCode,
		Message:    fmt.Sprintf("HTTP %d", resp.StatusCode),
		RetryAfter: resp.Header.Get("Retry-After"),
	}

	var parsed any
	if len(respBody) > 0 && json.Unmarshal(respBody, &parsed) == nil {
		apiErr.Body = parsed
		if m, ok := parsed.(map[string]any); ok {
			var msg string
			if detail, ok := m["detail"]; ok && detail != nil {
				switch v := detail.(type) {
				case string:
					msg = strings.TrimSpace(v)
				case []any:
					// FastAPI-style validation errors
					msgs := make([]string, 0, len(v))
					for _, item := range v {
						if entry, ok := item.(map[string]any); ok {
							if entryMsg, ok := entry["msg"].(string); ok && entryMsg != "" {
								msgs = append(msgs, entryMsg)
							}
						}
					}
					if len(msgs) > 0 {
						msg = fmt.Sprintf("%v", msgs)
					}
				}
			}
			if msg == "" {
				if errMsg, ok := m["error"].(string); ok && strings.TrimSpace(errMsg) != "" {
					msg = strings.TrimSpace(errMsg)
				}
			}
			if msg == "" {
				if mMsg, ok := m["message"].(string); ok && strings.TrimSpace(mMsg) != "" {
					msg = strings.TrimSpace(mMsg)
				}
			}
			if msg != "" {
				apiErr.Message = msg
			}
		}
	} else if trimmed := strings.TrimSpace(string(respBody)); trimmed != "" {
		apiErr.Body = trimmed
		apiErr.Message = trimmed
	}

	retryable := resp.StatusCode == 429 || resp.StatusCode == 503 || resp.StatusCode >= 500
	return apiErr, retryable
}

// retryDelay chooses the retry wait duration, honoring Retry-After on 429/503 if valid.
func retryDelay(attempt int, err error) time.Duration {
	if apiErr, ok := err.(*APIError); ok && (apiErr.Status == 429 || apiErr.Status == 503) && apiErr.RetryAfter != "" {
		if d, ok := parseRetryAfter(apiErr.RetryAfter); ok {
			return d
		}
	}
	return backoff(attempt)
}

// parseRetryAfter parses a Retry-After header as either seconds or HTTP-date, clamped to [0, maxRetryAfterDelay].
func parseRetryAfter(header string) (time.Duration, bool) {
	h := strings.TrimSpace(header)
	if h == "" {
		return 0, false
	}
	if secs, err := strconv.ParseFloat(h, 64); err == nil && !math.IsNaN(secs) && !math.IsInf(secs, 0) {
		if secs <= 0 {
			return 0, true
		}
		if secs >= maxRetryAfterDelay.Seconds() {
			return maxRetryAfterDelay, true
		}
		return time.Duration(secs * float64(time.Second)), true
	}
	if t, err := http.ParseTime(h); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0, true
		}
		if d > maxRetryAfterDelay {
			d = maxRetryAfterDelay
		}
		return d, true
	}
	return 0, false
}

// backoff returns a jittered exponential backoff duration.
func backoff(attempt int) time.Duration {
	base := 0.5 * math.Pow(2, float64(attempt))
	if base > 8.0 {
		base = 8.0
	}
	// Add jitter: 75% to 100% of base
	jitter := base * (0.75 + 0.25*rand.Float64())
	return time.Duration(jitter * float64(time.Second))
}
