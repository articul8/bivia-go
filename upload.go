package bivia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"
	"strings"
	"time"
)

// FileUpload describes a file to attach via multipart/form-data.
type FileUpload struct {
	// Field is the multipart field name: "image", "audio", "document", "video", or "signal".
	Field string
	// Filename is the name sent in the Content-Disposition header.
	Filename string
	// Reader provides the file content.
	Reader io.Reader
}

// RequestOption configures a single API call.
type RequestOption func(*requestOpts)

type requestOpts struct {
	files []FileUpload
}

// WithFile attaches a file to the request as a multipart upload.
// field is one of "image", "audio", "document", "video", or "signal".
// Call WithFile multiple times to attach several files.
func WithFile(field, filename string, r io.Reader) RequestOption {
	return func(o *requestOpts) {
		o.files = append(o.files, FileUpload{Field: field, Filename: filename, Reader: r})
	}
}

// WithFileUpload attaches a FileUpload to the request.
func WithFileUpload(f FileUpload) RequestOption {
	return func(o *requestOpts) {
		o.files = append(o.files, f)
	}
}

// doRequestWithOpts sends a request, using multipart when files are attached.
func doRequestWithOpts[T any](c *Client, ctx context.Context, method, path string, body any, opts ...RequestOption) (T, error) {
	var ro requestOpts
	for _, o := range opts {
		o(&ro)
	}
	if len(ro.files) == 0 {
		return doRequest[T](c, ctx, method, path, body)
	}
	return doMultipartRequest[T](c, ctx, method, path, body, ro.files)
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

func escapeQuotes(s string) string {
	return quoteEscaper.Replace(s)
}

func detectMIME(filename string, data []byte) string {
	if ext := filepath.Ext(filename); ext != "" {
		if t := mime.TypeByExtension(ext); t != "" {
			// Strip charset params if any (e.g. "text/plain; charset=utf-8")
			if semi := strings.IndexByte(t, ';'); semi >= 0 {
				t = strings.TrimSpace(t[:semi])
			}
			if t != "" {
				return t
			}
		}
	}
	if len(data) > 0 {
		return http.DetectContentType(data)
	}
	return "application/octet-stream"
}

func buildMultipartBody(body any, files []FileUpload) ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, "", fmt.Errorf("bivia: failed to marshal request: %w", err)
		}
		if err := w.WriteField("json", string(data)); err != nil {
			return nil, "", fmt.Errorf("bivia: failed to write json part: %w", err)
		}
	}

	for _, f := range files {
		if f.Reader == nil {
			return nil, "", fmt.Errorf("bivia: nil reader for file part %q", f.Field)
		}
		fileBytes, err := io.ReadAll(f.Reader)
		if err != nil {
			return nil, "", fmt.Errorf("bivia: failed to read file part %q: %w", f.Field, err)
		}
		filename := f.Filename
		if filename == "" {
			filename = filepath.Base(f.Field)
		}
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, escapeQuotes(f.Field), escapeQuotes(filename)))
		h.Set("Content-Type", detectMIME(filename, fileBytes))
		part, err := w.CreatePart(h)
		if err != nil {
			return nil, "", fmt.Errorf("bivia: failed to create file part %q: %w", f.Field, err)
		}
		if _, err := part.Write(fileBytes); err != nil {
			return nil, "", fmt.Errorf("bivia: failed to write file part %q: %w", f.Field, err)
		}
	}

	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf("bivia: failed to close multipart writer: %w", err)
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

// doMultipartRequest sends a multipart/form-data request with a JSON part and file parts.
func doMultipartRequest[T any](c *Client, ctx context.Context, method, path string, body any, files []FileUpload) (T, error) {
	var zero T
	payload, contentType, err := buildMultipartBody(body, files)
	if err != nil {
		return zero, err
	}

	var lastErr error
	attempts := 1 + c.maxRetries

	for attempt := 0; attempt < attempts; attempt++ {
		result, retry, err := doMultipartOnce[T](c, ctx, method, path, payload, contentType)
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

func doMultipartOnce[T any](c *Client, ctx context.Context, method, path string, payload []byte, contentType string) (T, bool, error) {
	var zero T

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(payload))
	if err != nil {
		return zero, false, fmt.Errorf("bivia: failed to create request: %w", err)
	}

	for k, v := range c.defaultHeaders {
		req.Header.Set(k, v)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", contentType)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return zero, false, ctx.Err()
		}
		return zero, true, fmt.Errorf("bivia: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, false, fmt.Errorf("bivia: failed to read response: %w", err)
	}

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
