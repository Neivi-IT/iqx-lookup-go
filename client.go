package iqxlookup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

const userAgent = "iqx-lookup-go/0.3.0"

// Client is the IQX Lookup API client.
type Client struct {
	config     Config
	httpClient *http.Client

	mu            sync.RWMutex
	lastRateLimit *RateLimitInfo
}

// New creates a new IQX Lookup client with the given API key and options.
func New(apiKey string, opts ...Option) *Client {
	cfg := Config{
		APIKey:  apiKey,
		BaseURL: ResolveBaseURL(),
		Timeout: DefaultTimeout,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	// Remove trailing slash from base URL.
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")

	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// ValidateEmail validates an email address.
//
// Calls GET /api/v1/email?address={address}
func (c *Client) ValidateEmail(ctx context.Context, address string) (*EmailValidationResult, error) {
	endpoint := fmt.Sprintf("/api/v1/email?address=%s", url.QueryEscape(address))
	var result EmailValidationResult
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidatePhone validates a phone number. The countryCode parameter is optional
// and can be passed as an empty string to omit it.
//
// Calls GET /api/v1/phone?number={number}&countryCode={countryCode}
func (c *Client) ValidatePhone(ctx context.Context, number string, countryCode string) (*PhoneValidationResult, error) {
	params := url.Values{}
	params.Set("number", number)
	if countryCode != "" {
		params.Set("countryCode", countryCode)
	}
	endpoint := "/api/v1/phone?" + params.Encode()
	var result PhoneValidationResult
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GeolocateIP geolocates an IP address. If ip is empty, the caller's own IP
// is geolocated.
//
// Calls GET /api/v1/ip/{ip} or GET /api/v1/ip (if ip is empty)
func (c *Client) GeolocateIP(ctx context.Context, ip string) (*IPGeolocation, error) {
	var endpoint string
	if ip == "" {
		endpoint = "/api/v1/ip"
	} else {
		endpoint = fmt.Sprintf("/api/v1/ip/%s", url.PathEscape(ip))
	}
	var result IPGeolocation
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidateVat validates a European VAT number.
//
// Calls GET /api/v1/vat/{countryCode}/{number}
func (c *Client) ValidateVat(ctx context.Context, countryCode string, number string) (*VatValidationResult, error) {
	endpoint := fmt.Sprintf("/api/v1/vat/%s/%s",
		url.PathEscape(countryCode),
		url.PathEscape(number),
	)
	var result VatValidationResult
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ParseUserAgent parses a user-agent string. If ua is empty, the server may
// use the request's own User-Agent header.
//
// Calls GET /api/v1/useragent?ua={ua}
func (c *Client) ParseUserAgent(ctx context.Context, ua string) (*UserAgentResult, error) {
	params := url.Values{}
	if ua != "" {
		params.Set("ua", ua)
	}
	endpoint := "/api/v1/useragent"
	if encoded := params.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	var result UserAgentResult
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidateIban validates an IBAN (International Bank Account Number).
//
// Calls GET /api/v1/iban/{iban}
func (c *Client) ValidateIban(ctx context.Context, iban string) (*IbanValidationResult, error) {
	endpoint := fmt.Sprintf("/api/v1/iban/%s", url.PathEscape(iban))
	var result IbanValidationResult
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidateBic validates a BIC (Bank Identifier Code).
//
// Calls GET /api/v1/bic/{bic}
func (c *Client) ValidateBic(ctx context.Context, bic string) (*BicValidationResult, error) {
	endpoint := fmt.Sprintf("/api/v1/bic/%s", url.PathEscape(bic))
	var result BicValidationResult
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// LookupDns performs a DNS lookup for a domain. The types parameter is optional
// and can be passed as an empty string to query all record types.
//
// Calls GET /api/v1/dns/{domain}?type={types}
func (c *Client) LookupDns(ctx context.Context, domain string, types string) (*DnsLookupResult, error) {
	params := url.Values{}
	if types != "" {
		params.Set("type", types)
	}
	endpoint := fmt.Sprintf("/api/v1/dns/%s", url.PathEscape(domain))
	if encoded := params.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	var result DnsLookupResult
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CheckSsl checks the SSL certificate of a domain.
//
// Calls GET /api/v1/ssl/{domain}
func (c *Client) CheckSsl(ctx context.Context, domain string) (*SslCertificateResult, error) {
	endpoint := fmt.Sprintf("/api/v1/ssl/%s", url.PathEscape(domain))
	var result SslCertificateResult
	if err := c.doRequest(ctx, endpoint, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AnalyzePassword analyzes the strength of a password.
//
// Calls POST /api/v1/password/strength
func (c *Client) AnalyzePassword(ctx context.Context, password string) (*PasswordStrengthResult, error) {
	var result PasswordStrengthResult
	body := map[string]string{"password": password}
	if err := c.doPostRequest(ctx, "/api/v1/password/strength", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidateCreditCard validates a credit card number.
//
// Calls POST /api/v1/creditcard/validate
func (c *Client) ValidateCreditCard(ctx context.Context, cardNumber string) (*CreditCardValidationResult, error) {
	var result CreditCardValidationResult
	body := map[string]string{"cardNumber": cardNumber}
	if err := c.doPostRequest(ctx, "/api/v1/creditcard/validate", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// LastRateLimitInfo returns the rate limit information from the most recent API
// response. Returns nil if no request has been made yet.
func (c *Client) LastRateLimitInfo() *RateLimitInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.lastRateLimit == nil {
		return nil
	}
	copied := *c.lastRateLimit
	return &copied
}

// doRequest performs an HTTP GET request to the given endpoint, decodes the
// JSON response into target, and handles error status codes and rate limit
// headers.
func (c *Client) doRequest(ctx context.Context, endpoint string, target interface{}) error {
	reqURL := c.config.BaseURL + endpoint

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return fmt.Errorf("iqx-lookup: failed to create request: %w", err)
	}

	req.Header.Set("X-Api-Key", c.config.APIKey)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("iqx-lookup: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("iqx-lookup: failed to read response body: %w", err)
	}

	// Extract rate limit headers.
	c.extractRateLimitInfo(resp.Header)

	// Handle error status codes.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.mapStatusError(resp.StatusCode, resp.Header, body)
	}

	// Decode success response.
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("iqx-lookup: failed to decode response: %w", err)
	}

	return nil
}

// doPostRequest performs an HTTP POST request with a JSON body to the given
// endpoint, decodes the JSON response into target, and handles error status
// codes and rate limit headers.
func (c *Client) doPostRequest(ctx context.Context, endpoint string, body interface{}, target interface{}) error {
	reqURL := c.config.BaseURL + endpoint

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("iqx-lookup: failed to marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("iqx-lookup: failed to create request: %w", err)
	}

	req.Header.Set("X-Api-Key", c.config.APIKey)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("iqx-lookup: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("iqx-lookup: failed to read response body: %w", err)
	}

	c.extractRateLimitInfo(resp.Header)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.mapStatusError(resp.StatusCode, resp.Header, respBody)
	}

	if err := json.Unmarshal(respBody, target); err != nil {
		return fmt.Errorf("iqx-lookup: failed to decode response: %w", err)
	}

	return nil
}

// extractRateLimitInfo reads rate limit headers from the response and stores
// them for later retrieval via LastRateLimitInfo.
func (c *Client) extractRateLimitInfo(header http.Header) {
	limitStr := header.Get("X-RateLimit-Limit")
	remainingStr := header.Get("X-RateLimit-Remaining")
	resetStr := header.Get("X-RateLimit-Reset")

	if limitStr == "" && remainingStr == "" && resetStr == "" {
		return
	}

	info := &RateLimitInfo{}
	if v, err := strconv.Atoi(limitStr); err == nil {
		info.Limit = v
	}
	if v, err := strconv.Atoi(remainingStr); err == nil {
		info.Remaining = v
	}
	if v, err := strconv.ParseInt(resetStr, 10, 64); err == nil {
		info.Reset = v
	}

	c.mu.Lock()
	c.lastRateLimit = info
	c.mu.Unlock()
}

// mapStatusError creates a typed error based on the HTTP status code.
//
// The body is parsed as JSON once when it appears to be JSON-shaped so
// dispatchers needing structured fields (e.g. the 402 branch reading
// tier/limit/reason) can read them without re-parsing — mirror of the
// body-capture-then-dispatch pattern used in the TypeScript and Python
// SDKs (Neivi-IT/iqx-lookup-{typescript,python}).
func (c *Client) mapStatusError(statusCode int, header http.Header, body []byte) error {
	parsed, message := parseErrorBody(body, statusCode)

	base := &IqxLookupError{
		StatusCode: statusCode,
		Message:    message,
	}

	switch statusCode {
	case http.StatusUnauthorized:
		return &UnauthorizedError{IqxLookupError: base}
	case http.StatusPaymentRequired:
		ple := &PlanLimitExceededError{IqxLookupError: base}
		if parsed != nil {
			if v, ok := parsed["tier"].(string); ok {
				ple.Tier = v
			}
			// JSON numbers decode as float64; coerce to int defensively.
			if v, ok := parsed["limit"].(float64); ok {
				ple.Limit = int(v)
			}
			if v, ok := parsed["reason"].(string); ok {
				// Forward-compat: only assign when the value matches one of the
				// known constants; unknown strings stay as the empty PlanLimitReason
				// so consumers fall through to the legacy "upgrade your plan" branch.
				switch PlanLimitReason(v) {
				case ReasonQuotaExceeded, ReasonTenantResolutionFailed, ReasonLimitResolutionFailed:
					ple.Reason = PlanLimitReason(v)
				}
			}
		}
		return ple
	case http.StatusForbidden:
		return &ForbiddenError{IqxLookupError: base}
	case http.StatusNotFound:
		return &NotFoundError{IqxLookupError: base}
	case http.StatusTooManyRequests:
		rle := &RateLimitError{IqxLookupError: base}
		if v := header.Get("X-RateLimit-Limit"); v != "" {
			rle.Limit, _ = strconv.Atoi(v)
		}
		if v := header.Get("X-RateLimit-Remaining"); v != "" {
			rle.Remaining, _ = strconv.Atoi(v)
		}
		if v := header.Get("X-RateLimit-Reset"); v != "" {
			rle.Reset, _ = strconv.ParseInt(v, 10, 64)
		}
		if v := header.Get("Retry-After"); v != "" {
			rle.RetryAfter, _ = strconv.Atoi(v)
		}
		return rle
	case http.StatusServiceUnavailable:
		return &ServiceUnavailableError{IqxLookupError: base}
	default:
		return base
	}
}

// parseErrorBody tries to parse the response body as a JSON object once,
// returning both the parsed map (or nil if the body is not a JSON object)
// and the extracted human-readable message. Falls back to the raw body
// text, then to the HTTP status text, for the message half.
//
// The parsed map is then available to dispatchers that need to read
// structured fields without re-parsing the bytes — currently the 402
// branch (tier/limit/reason).
func parseErrorBody(body []byte, statusCode int) (map[string]any, string) {
	raw := strings.TrimSpace(string(body))
	if raw == "" {
		return nil, http.StatusText(statusCode)
	}

	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		// Body is not a JSON object — surface the raw text as the message.
		return nil, raw
	}

	// Try a few common message keys.
	for _, key := range []string{"message", "error", "detail", "errorMessage"} {
		if v, ok := parsed[key].(string); ok && v != "" {
			return parsed, v
		}
	}
	// JSON parsed but no recognizable message field — fall back to raw text
	// while keeping the parsed dict available.
	return parsed, raw
}
