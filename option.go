package bivia

import (
	"net/http"
	"strings"
	"time"
)

// Option configures the Client.
type Option func(*Client)

// WithAPIKey sets the API key for authentication.
func WithAPIKey(key string) Option {
	return func(c *Client) {
		c.apiKey = key
	}
}

// WithBaseURL sets the base URL for the API.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.timeout = d
	}
}

// WithMaxRetries sets the maximum number of retry attempts for failed requests.
// Retries apply to 429, 503, 5xx, timeout, and connection errors.
func WithMaxRetries(n int) Option {
	return func(c *Client) {
		c.maxRetries = n
	}
}

// WithDefaultHeaders sets extra headers sent on every request.
// Authorization, Accept, and Content-Type are reserved and will be filtered out.
func WithDefaultHeaders(headers map[string]string) Option {
	return func(c *Client) {
		for k, v := range headers {
			low := strings.ToLower(k)
			if low == "authorization" || low == "accept" || low == "content-type" {
				continue
			}
			c.defaultHeaders[http.CanonicalHeaderKey(k)] = v
		}
	}
}

// WithHTTPClient sets a custom *http.Client for API requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}
