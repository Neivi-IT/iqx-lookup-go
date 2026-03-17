package iqxlookup

import "fmt"

// IqxLookupError is the base error type for all IQX Lookup API errors.
type IqxLookupError struct {
	StatusCode int
	Message    string
}

func (e *IqxLookupError) Error() string {
	return fmt.Sprintf("iqx-lookup: HTTP %d: %s", e.StatusCode, e.Message)
}

// UnauthorizedError indicates the API key is missing or invalid (HTTP 401).
type UnauthorizedError struct {
	*IqxLookupError
}

// ForbiddenError indicates the API key does not have permission (HTTP 403).
type ForbiddenError struct {
	*IqxLookupError
}

// NotFoundError indicates the requested resource was not found (HTTP 404).
type NotFoundError struct {
	*IqxLookupError
}

// ServiceUnavailableError indicates the server is temporarily unavailable (HTTP 503).
type ServiceUnavailableError struct {
	*IqxLookupError
}

// RateLimitError indicates the rate limit has been exceeded (HTTP 429).
type RateLimitError struct {
	*IqxLookupError
	RetryAfter int
	Limit      int
	Remaining  int
	Reset      int64
}
