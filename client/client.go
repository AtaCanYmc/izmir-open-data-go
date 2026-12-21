package client

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/AtaCanYmc/izmir-open-data-go/core"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Version is the client library version, sent in the User-Agent header.
const Version = "0.1.0" // x-release-please-version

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
	HTTPClient      HTTPClient
}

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

// NewClient initializes a new Izmir Open Data client.
func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		BaseURL:         "https://openapi.izmir.bel.tr/api/",
		CKANBaseURL:     "https://acikveri.bizizmir.com/api/3/action/",
		CKANDumpBaseURL: "https://acikveri.bizizmir.com/datastore/dump/",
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

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return target, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "izmir-open-data-go/" + Version)
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return target, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return target, core.NewAPIError(resp.StatusCode, resp.Status)
	}

	if resp.StatusCode == http.StatusNoContent {
		return target, nil
	}

	if err := json.NewDecoder(resp.Body).Decode(&target); err != nil {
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

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return target, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "izmir-open-data-go/" + Version)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return target, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return target, core.NewAPIError(resp.StatusCode, resp.Status)
	}

	var envelope ckanResponse
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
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

// GetCSV fetches a CSV file and returns the parsed rows as slices of strings.
// Note: A more robust implementation would use reflection or gocsv to parse directly to structs.
func GetCSV(ctx context.Context, c *Client, reqURL string, delimiter rune) ([]map[string]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "izmir-open-data-go/" + Version)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, core.NewAPIError(resp.StatusCode, resp.Status)
	}

	reader := csv.NewReader(resp.Body)
	reader.Comma = delimiter
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		if err == io.EOF {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to parse CSV: %w", err)
	}

	if len(records) == 0 {
		return []map[string]string{}, nil
	}

	headers := records[0]
	// Clean headers
	for i, h := range headers {
		headers[i] = strings.Trim(strings.TrimSpace(h), "\"")
	}

	var results []map[string]string
	for _, row := range records[1:] {
		m := make(map[string]string)
		for i, v := range row {
			if i < len(headers) {
				m[headers[i]] = strings.Trim(strings.TrimSpace(v), "\"")
			}
		}
		results = append(results, m)
	}

	return results, nil
}
