package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/AtaCanYmc/izmir-open-data-go/core"
)

// Version is the client library version, sent in the User-Agent header.
const Version = "0.2.0" // x-release-please-version

// HTTPClient interface for mocking in tests.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client represents the core Izmir Open Data client.
type Client struct {
	APIKey          string
	BaseURL         string
	CKANBaseURL     string
	CKANDumpBaseURL string
	// OpenDataBaseURL is the municipality's newer Open Data API, which
	// serves İZSU and other recent datasets.
	OpenDataBaseURL string
	HTTPClient      HTTPClient
	// MaxResponseBytes caps how many bytes of a response body are read.
	// Zero means no limit. A larger body fails with ErrResponseTooLarge.
	MaxResponseBytes int64
	// Retry controls retries of failed requests. The zero value disables them.
	Retry RetryPolicy
	// Logger, when non-nil, receives structured request and error logs.
	Logger *slog.Logger

	// sleep waits between retries; tests replace it.
	sleep func(ctx context.Context, d time.Duration) error
}

// ErrResponseTooLarge is returned when a response body is longer than
// Client.MaxResponseBytes.
var ErrResponseTooLarge = errors.New("client: response body exceeds MaxResponseBytes")

// ClientOption allows configuring the client.
type ClientOption func(*Client)

// WithAPIKey sets the API key for the client.
func WithAPIKey(apiKey string) ClientOption {
	return func(c *Client) {
		c.APIKey = apiKey
	}
}

// WithHTTPClient allows passing a custom HTTP client.
func WithHTTPClient(client HTTPClient) ClientOption {
	return func(c *Client) {
		c.HTTPClient = client
	}
}

// WithRetry enables retries of failed requests with p. See RetryPolicy.
func WithRetry(p RetryPolicy) ClientOption {
	return func(c *Client) {
		c.Retry = p
	}
}

// WithMaxResponseBytes caps the size of response bodies. Zero means no limit.
func WithMaxResponseBytes(n int64) ClientOption {
	return func(c *Client) {
		c.MaxResponseBytes = n
	}
}

// WithLogger enables structured stdlib log/slog request logging.
func WithLogger(logger *slog.Logger) ClientOption {
	return func(c *Client) {
		c.Logger = logger
	}
}

// NewClient initializes a new Izmir Open Data client.
func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		BaseURL:         "https://openapi.izmir.bel.tr/api/",
		CKANBaseURL:     "https://acikveri.bizizmir.com/api/3/action/",
		CKANDumpBaseURL: "https://acikveri.bizizmir.com/datastore/dump/",
		OpenDataBaseURL: "https://acikveriwapi.izmir.bel.tr/",
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Get performs a standard GET request and decodes the JSON response into the target struct.
func Get[T any](ctx context.Context, c *Client, path string) (T, error) {
	var target T
	reqURL := strings.TrimRight(c.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")

	resp, err := c.do(ctx, reqURL, true)
	if err != nil {
		return target, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return target, nil
	}

	if err := decodeJSONBody(resp.Body, &target); err != nil {
		return target, fmt.Errorf("failed to decode json response: %w", err)
	}

	return target, nil
}

// ckanResponse represents the generic envelope for CKAN API.
type ckanResponse struct {
	Success bool            `json:"success"`
	Error   *ckanErrorObj   `json:"error,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
}

type ckanErrorObj struct {
	Message string `json:"message"`
}

// GetCKAN fetches data from CKAN API.
func GetCKAN[T any](ctx context.Context, c *Client, action string, params map[string]string) (T, error) {
	var target T
	reqURL := strings.TrimRight(c.CKANBaseURL, "/") + "/" + strings.TrimLeft(action, "/")

	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Add(k, v)
		}
		reqURL += "?" + q.Encode()
	}

	resp, err := c.do(ctx, reqURL, false)
	if err != nil {
		return target, err
	}
	defer resp.Body.Close()

	var envelope ckanResponse
	if err := decodeJSONBody(resp.Body, &envelope); err != nil {
		return target, fmt.Errorf("failed to decode CKAN json response: %w", err)
	}

	if !envelope.Success {
		errMsg := "Unknown CKAN error"
		if envelope.Error != nil && envelope.Error.Message != "" {
			errMsg = envelope.Error.Message
		}
		return target, &core.CKANError{Message: errMsg}
	}

	if err := json.Unmarshal(envelope.Result, &target); err != nil {
		return target, fmt.Errorf("failed to decode CKAN result: %w", err)
	}

	return target, nil
}

// GetCKANDump fetches the whole datastore table of a CKAN resource as JSON
// from CKANDumpBaseURL. The resource ID is escaped as one path segment.
func GetCKANDump[T any](ctx context.Context, c *Client, resourceID string) (T, error) {
	var target T
	seg, err := PathSegment(strings.TrimSpace(resourceID))
	if err != nil {
		return target, err
	}
	reqURL := strings.TrimRight(c.CKANDumpBaseURL, "/") + "/" + seg + "?format=json"

	resp, err := c.do(ctx, reqURL, false)
	if err != nil {
		return target, err
	}
	defer resp.Body.Close()

	if err := decodeJSONBody(resp.Body, &target); err != nil {
		return target, fmt.Errorf("failed to decode CKAN dump: %w", err)
	}
	return target, nil
}

// decodeJSONBody reads through EOF before decoding, so a complete JSON value
// followed by oversized or invalid trailing data cannot bypass the body limit.
func decodeJSONBody(body io.Reader, target any) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

// openDataEnvelope holds the status fields that Open Data API responses
// carry next to their data.
type openDataEnvelope struct {
	OK           *bool  `json:"ok"`
	StatusCode   int    `json:"statusCode"`
	ErrorMessage string `json:"errorMessage"`
}

// GetOpenData fetches JSON from OpenDataBaseURL and decodes the whole
// response, envelope included, into T. path is relative, such as
// "AcikVeriIzsuApi/DamWaterStatus"; query values go in params and are sent
// sorted by key, with empty values left out.
//
// GetOpenDataBytes performs a GET request to the Open Data API and returns the
// raw response body and Content-Type header.
func GetOpenDataBytes(ctx context.Context, c *Client, path string, params map[string]string) ([]byte, string, error) {
	reqURL, err := buildOpenDataURL(c.OpenDataBaseURL, path, params)
	if err != nil {
		return nil, "", err
	}

	resp, err := c.do(ctx, reqURL, false)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read Open Data response: %w", err)
	}
	return body, resp.Header.Get("Content-Type"), nil
}

func buildOpenDataURL(baseURL, path string, params map[string]string) (string, error) {
	path = strings.TrimLeft(path, "/")
	if path == "" || strings.Contains(path, "..") || strings.ContainsAny(path, "?#\\") || strings.Contains(path, "://") {
		return "", fmt.Errorf("client: invalid Open Data path %q", path)
	}
	reqURL := strings.TrimRight(baseURL, "/") + "/" + path
	q := url.Values{}
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	if len(q) > 0 {
		reqURL += "?" + q.Encode()
	}
	return reqURL, nil
}

// GetOpenData performs a GET request to the Open Data API and decodes JSON into T.
// A response whose envelope says "ok": false is returned as *core.APIError
// with its errorMessage, and with its statusCode when that is 400-599
// (otherwise 502).
func GetOpenData[T any](ctx context.Context, c *Client, path string, params map[string]string) (T, error) {
	var target T
	reqURL, err := buildOpenDataURL(c.OpenDataBaseURL, path, params)
	if err != nil {
		return target, err
	}
	body, _, err := GetOpenDataBytes(ctx, c, path, params)
	if err != nil {
		return target, err
	}

	var env openDataEnvelope
	if json.Unmarshal(body, &env) == nil && env.OK != nil && !*env.OK {
		status := env.StatusCode
		if status < 400 || status > 599 {
			status = http.StatusBadGateway
		}
		msg := env.ErrorMessage
		if msg == "" {
			msg = "Open Data API error"
		}
		snippet := body
		if len(snippet) > maxErrorBody {
			snippet = snippet[:maxErrorBody]
		}
		return target, &core.APIError{
			StatusCode: status,
			Message:    msg,
			URL:        reqURL,
			Body:       strings.TrimSpace(string(snippet)),
		}
	}

	if err := json.Unmarshal(body, &target); err != nil {
		return target, fmt.Errorf("failed to decode Open Data response: %w", err)
	}
	return target, nil
}

// maxErrorBody is how much of an error response body APIError keeps.
const maxErrorBody = 4 << 10

// do sends a GET request and returns the response when its status is below
// 400, retrying as c.Retry allows. The caller must close the body. withAuth
// adds the API key, which is only sent to BaseURL; CKAN and file hosts never
// receive it.
func (c *Client) do(ctx context.Context, reqURL string, withAuth bool) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		resp, err := c.doOnce(ctx, reqURL, withAuth)
		if err == nil {
			return resp, nil
		}
		delay, ok := c.Retry.next(ctx, attempt, err)
		if !ok {
			if ctxErr := ctx.Err(); ctxErr != nil && !errors.Is(err, ctxErr) {
				return nil, errors.Join(err, ctxErr)
			}
			return nil, err
		}
		sleep := c.sleep
		if sleep == nil {
			sleep = sleepCtx
		}
		waitErr := sleep(ctx, delay)
		if waitErr == nil {
			// The timer and context may become ready at the same time.
			waitErr = ctx.Err()
		}
		if waitErr != nil {
			return nil, errors.Join(err, waitErr)
		}
	}
}

// doOnce makes a single request attempt.
func (c *Client) doOnce(ctx context.Context, reqURL string, withAuth bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w: %w", errBadRequest, err)
	}
	req.Header.Set("User-Agent", "izmir-open-data-go/"+Version)
	if withAuth && c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	start := time.Now()
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		if c.Logger != nil {
			c.Logger.WarnContext(ctx, "izmir request failed",
				slog.String("url", reqURL),
				slog.Duration("duration", time.Since(start)),
				slog.Any("error", err),
			)
		}
		return nil, fmt.Errorf("request failed: %w", err)
	}
	if c.Logger != nil {
		c.Logger.DebugContext(ctx, "izmir request completed",
			slog.String("url", reqURL),
			slog.Int("status", resp.StatusCode),
			slog.Duration("duration", time.Since(start)),
		)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return nil, &core.APIError{
			StatusCode: resp.StatusCode,
			Message:    resp.Status,
			URL:        reqURL,
			Body:       strings.TrimSpace(string(body)),
			RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"), time.Now()),
		}
	}

	if c.MaxResponseBytes > 0 {
		resp.Body = &limitedBody{rc: resp.Body, remaining: c.MaxResponseBytes}
	}
	return resp, nil
}

// parseRetryAfter reads a Retry-After value given in seconds or as an HTTP
// date. It returns zero for a missing, invalid or past value.
func parseRetryAfter(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.ParseInt(v, 10, 64); err == nil {
		if secs < 0 {
			return 0
		}
		const maxSecs = math.MaxInt64 / int64(time.Second)
		if secs >= maxSecs {
			return time.Duration(math.MaxInt64)
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := t.Sub(now); d > 0 {
			return d
		}
	}
	return 0
}

// limitedBody fails with ErrResponseTooLarge once more than remaining bytes
// have been read, instead of silently truncating like io.LimitReader.
type limitedBody struct {
	rc        io.ReadCloser
	remaining int64
}

func (l *limitedBody) Read(p []byte) (int, error) {
	if l.remaining < 0 {
		return 0, ErrResponseTooLarge
	}
	// Read one byte past the limit so an exact-size body still succeeds.
	if int64(len(p)) > l.remaining {
		p = p[:l.remaining+1]
	}
	n, err := l.rc.Read(p)
	l.remaining -= int64(n)
	if l.remaining < 0 {
		return n + int(l.remaining), ErrResponseTooLarge
	}
	return n, err
}

func (l *limitedBody) Close() error { return l.rc.Close() }
