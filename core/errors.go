package core

import (
	"fmt"
	"strings"
	"time"
)

// APIError represents an error returned by the API.
type APIError struct {
	StatusCode int
	// Message is the HTTP status line, such as "404 Not Found".
	Message string
	// URL is the request URL that failed.
	URL string
	// Body holds the start of the response body, at most 4 KiB, with
	// surrounding whitespace removed. Upstream services often explain the
	// failure here, for example {"Message":"Lutfen gecerli parametre giriniz."}.
	Body string
	// RetryAfter is the delay the server asked for in a Retry-After header,
	// or zero if the header was missing or invalid.
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	msg := e.Message
	if e.Body != "" {
		body := e.Body
		if len(body) > 200 {
			body = strings.ToValidUTF8(body[:200], "") + "..."
		}
		msg += ": " + body
	}
	if e.StatusCode != 0 {
		return fmt.Sprintf("API error (status %d): %s", e.StatusCode, msg)
	}
	return fmt.Sprintf("API error: %s", msg)
}

// NewAPIError creates a new APIError.
func NewAPIError(statusCode int, message string) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Message:    message,
	}
}

// CKANError represents an error specific to the CKAN API.
type CKANError struct {
	Message string
}

func (e *CKANError) Error() string {
	return fmt.Sprintf("CKAN error: %s", e.Message)
}
