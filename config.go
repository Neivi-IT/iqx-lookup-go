package iqxlookup

import (
	"os"
	"time"
)

const (
	// DefaultBaseURL is the default base URL for the IQX Lookup API.
	DefaultBaseURL = "https://api.iqxlookup.neivi.es"

	// DefaultTimeout is the default HTTP client timeout.
	DefaultTimeout = 10 * time.Second
)

// ResolveBaseURL returns the base URL using priority:
// LOOKUP_BASE_URL env var > DefaultBaseURL.
func ResolveBaseURL() string {
	if env := os.Getenv("LOOKUP_BASE_URL"); env != "" {
		return env
	}
	return DefaultBaseURL
}

// Config holds the configuration for the IQX Lookup client.
type Config struct {
	APIKey  string
	BaseURL string
	Timeout time.Duration
}

// Option is a functional option for configuring the client.
type Option func(*Config)

// WithBaseURL sets a custom base URL for the API.
func WithBaseURL(url string) Option {
	return func(c *Config) {
		c.BaseURL = url
	}
}

// WithTimeout sets a custom HTTP client timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Config) {
		c.Timeout = d
	}
}
