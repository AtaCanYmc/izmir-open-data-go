package core

import "fmt"

// APIError represents an error returned by the API.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.StatusCode != 0 {
		return fmt.Sprintf("API error (status %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("API error: %s", e.Message)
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
