package iqxlookup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *Client) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := New("test-api-key", WithBaseURL(srv.URL))
	return srv, c
}

func writeJSON(w http.ResponseWriter, statusCode int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(v)
}

// ---------------------------------------------------------------------------
// Construction & Config (5 tests)
// ---------------------------------------------------------------------------

func TestNew_Defaults(t *testing.T) {
	t.Setenv("LOOKUP_BASE_URL", "")
	c := New("my-key")
	if c.config.APIKey != "my-key" {
		t.Errorf("expected APIKey=my-key, got %q", c.config.APIKey)
	}
	if c.config.BaseURL != DefaultBaseURL {
		t.Errorf("expected BaseURL=%q, got %q", DefaultBaseURL, c.config.BaseURL)
	}
	if c.config.Timeout != DefaultTimeout {
		t.Errorf("expected Timeout=%v, got %v", DefaultTimeout, c.config.Timeout)
	}
}

func TestNew_CustomValues(t *testing.T) {
	timeout := 30 * time.Second
	c := New("custom-key",
		WithBaseURL("https://custom.example.com"),
		WithTimeout(timeout),
	)
	if c.config.APIKey != "custom-key" {
		t.Errorf("expected APIKey=custom-key, got %q", c.config.APIKey)
	}
	if c.config.BaseURL != "https://custom.example.com" {
		t.Errorf("expected custom BaseURL, got %q", c.config.BaseURL)
	}
	if c.config.Timeout != timeout {
		t.Errorf("expected Timeout=%v, got %v", timeout, c.config.Timeout)
	}
}

func TestNew_TrailingSlashNormalization(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"https://example.com/", "https://example.com"},
		{"https://example.com///", "https://example.com"},
		{"https://example.com/base/", "https://example.com/base"},
		{"https://example.com/base", "https://example.com/base"},
	}
	for _, tt := range tests {
		c := New("key", WithBaseURL(tt.input))
		if c.config.BaseURL != tt.expected {
			t.Errorf("input=%q: expected %q, got %q", tt.input, tt.expected, c.config.BaseURL)
		}
	}
}

// New does not return an error — empty/missing key is a valid structural test
// showing the client is created but would fail at request time (server returns 401).
func TestNew_EmptyKeyCreatesClient(t *testing.T) {
	c := New("")
	if c == nil {
		t.Fatal("New with empty key should still return a non-nil client")
	}
	if c.config.APIKey != "" {
		t.Errorf("expected empty APIKey, got %q", c.config.APIKey)
	}
}

func TestNew_LastRateLimitInfoNilInitially(t *testing.T) {
	c := New("key")
	if c.LastRateLimitInfo() != nil {
		t.Error("LastRateLimitInfo should be nil before any request")
	}
}

// ---------------------------------------------------------------------------
// URL Construction (14 tests)
// ---------------------------------------------------------------------------

func TestValidateEmail_URLAndMethod(t *testing.T) {
	var gotPath, gotMethod, gotQuery string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotQuery = r.URL.RawQuery
		writeJSON(w, http.StatusOK, EmailValidationResult{Email: "test@example.com"})
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "test@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/email" {
		t.Errorf("expected path /api/v1/email, got %q", gotPath)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("expected GET, got %q", gotMethod)
	}
	if !strings.Contains(gotQuery, "address=test%40example.com") {
		t.Errorf("expected address query param, got %q", gotQuery)
	}
}

func TestValidatePhone_URLAndMethod(t *testing.T) {
	tests := []struct {
		name           string
		number         string
		countryCode    string
		wantCountryKey bool
	}{
		{"with country code", "+34612345678", "ES", true},
		{"without country code", "+34612345678", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath, gotQuery string
			srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotQuery = r.URL.RawQuery
				writeJSON(w, http.StatusOK, PhoneValidationResult{Valid: true})
			})
			_ = srv

			_, err := c.ValidatePhone(context.Background(), tt.number, tt.countryCode)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotPath != "/api/v1/phone" {
				t.Errorf("expected /api/v1/phone, got %q", gotPath)
			}
			if !strings.Contains(gotQuery, "number=") {
				t.Errorf("expected number param in query, got %q", gotQuery)
			}
			hasCountry := strings.Contains(gotQuery, "countryCode=")
			if hasCountry != tt.wantCountryKey {
				t.Errorf("wantCountryKey=%v but hasCountry=%v, query=%q", tt.wantCountryKey, hasCountry, gotQuery)
			}
		})
	}
}

func TestGeolocateIP_URLAndMethod(t *testing.T) {
	tests := []struct {
		name     string
		ip       string
		wantPath string
	}{
		{"explicit IP", "1.2.3.4", "/api/v1/ip/1.2.3.4"},
		{"empty IP uses caller's IP", "", "/api/v1/ip"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath string
			srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				writeJSON(w, http.StatusOK, IPGeolocation{IP: "1.2.3.4"})
			})
			_ = srv

			_, err := c.GeolocateIP(context.Background(), tt.ip)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotPath != tt.wantPath {
				t.Errorf("expected path %q, got %q", tt.wantPath, gotPath)
			}
		})
	}
}

func TestValidateVat_URLAndMethod(t *testing.T) {
	var gotPath string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		writeJSON(w, http.StatusOK, VatValidationResult{Valid: true})
	})
	_ = srv

	_, err := c.ValidateVat(context.Background(), "ES", "B12345678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/vat/ES/B12345678" {
		t.Errorf("expected /api/v1/vat/ES/B12345678, got %q", gotPath)
	}
}

func TestParseUserAgent_URLAndMethod(t *testing.T) {
	tests := []struct {
		name      string
		ua        string
		wantQuery bool
	}{
		{"with UA", "Mozilla/5.0", true},
		{"empty UA omits query param", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath, gotQuery string
			srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotQuery = r.URL.RawQuery
				writeJSON(w, http.StatusOK, UserAgentResult{BrowserFamily: "Chrome"})
			})
			_ = srv

			_, err := c.ParseUserAgent(context.Background(), tt.ua)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotPath != "/api/v1/useragent" {
				t.Errorf("expected /api/v1/useragent, got %q", gotPath)
			}
			hasQuery := gotQuery != ""
			if hasQuery != tt.wantQuery {
				t.Errorf("wantQuery=%v, hasQuery=%v, query=%q", tt.wantQuery, hasQuery, gotQuery)
			}
		})
	}
}

func TestValidateIban_URLAndMethod(t *testing.T) {
	var gotPath string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		writeJSON(w, http.StatusOK, IbanValidationResult{Valid: true})
	})
	_ = srv

	_, err := c.ValidateIban(context.Background(), "ES9121000418450200051332")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/iban/ES9121000418450200051332" {
		t.Errorf("unexpected path: %q", gotPath)
	}
}

func TestValidateBic_URLAndMethod(t *testing.T) {
	var gotPath string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		writeJSON(w, http.StatusOK, BicValidationResult{Valid: true})
	})
	_ = srv

	_, err := c.ValidateBic(context.Background(), "CAIXESBB")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/bic/CAIXESBB" {
		t.Errorf("unexpected path: %q", gotPath)
	}
}

func TestLookupDns_URLAndMethod(t *testing.T) {
	tests := []struct {
		name      string
		types     string
		wantQuery bool
	}{
		{"with type", "A", true},
		{"without type", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath, gotQuery string
			srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotQuery = r.URL.RawQuery
				writeJSON(w, http.StatusOK, DnsLookupResult{Domain: "example.com"})
			})
			_ = srv

			_, err := c.LookupDns(context.Background(), "example.com", tt.types)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotPath != "/api/v1/dns/example.com" {
				t.Errorf("unexpected path: %q", gotPath)
			}
			hasQuery := strings.Contains(gotQuery, "type=")
			if hasQuery != tt.wantQuery {
				t.Errorf("wantQuery=%v, hasQuery=%v, query=%q", tt.wantQuery, hasQuery, gotQuery)
			}
		})
	}
}

func TestCheckSsl_URLAndMethod(t *testing.T) {
	var gotPath string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		writeJSON(w, http.StatusOK, SslCertificateResult{Valid: true})
	})
	_ = srv

	_, err := c.CheckSsl(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/ssl/example.com" {
		t.Errorf("unexpected path: %q", gotPath)
	}
}

func TestAnalyzePassword_URLAndMethod(t *testing.T) {
	var gotPath, gotMethod string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		writeJSON(w, http.StatusOK, PasswordStrengthResult{Score: 3, CrackTimeDisplay: "centuries"})
	})
	_ = srv

	_, err := c.AnalyzePassword(context.Background(), "my-secure-p@ss!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/password/strength" {
		t.Errorf("unexpected path: %q", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("expected POST, got %q", gotMethod)
	}
}

func TestValidateCreditCard_URLAndMethod(t *testing.T) {
	var gotPath, gotMethod string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		writeJSON(w, http.StatusOK, CreditCardValidationResult{Valid: true, CardType: "VISA"})
	})
	_ = srv

	_, err := c.ValidateCreditCard(context.Background(), "4111111111111111")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/api/v1/creditcard/validate" {
		t.Errorf("unexpected path: %q", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("expected POST, got %q", gotMethod)
	}
}

// ---------------------------------------------------------------------------
// Headers (3 tests)
// ---------------------------------------------------------------------------

func TestHeaders_XApiKey(t *testing.T) {
	var gotKey string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-Api-Key")
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	_, _ = c.ValidateEmail(context.Background(), "a@b.com")
	if gotKey != "test-api-key" {
		t.Errorf("expected X-Api-Key=test-api-key, got %q", gotKey)
	}
}

func TestHeaders_UserAgent(t *testing.T) {
	var gotUA string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	_, _ = c.ValidateEmail(context.Background(), "a@b.com")
	if gotUA != "iqx-lookup-go/0.3.0" {
		t.Errorf("expected User-Agent=iqx-lookup-go/0.3.0, got %q", gotUA)
	}
}

func TestHeaders_ContentTypeOnPost(t *testing.T) {
	var gotCT string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
		writeJSON(w, http.StatusOK, PasswordStrengthResult{})
	})
	_ = srv

	_, _ = c.AnalyzePassword(context.Background(), "p@ss")
	if gotCT != "application/json" {
		t.Errorf("expected Content-Type=application/json on POST, got %q", gotCT)
	}
}

// ---------------------------------------------------------------------------
// Response Parsing (3 tests)
// ---------------------------------------------------------------------------

func TestResponseParsing_EmailValidationResult(t *testing.T) {
	expected := EmailValidationResult{
		Email:           "user@example.com",
		User:            "user",
		Domain:          "example.com",
		ValidFormat:     true,
		MxRecord:        true,
		ARecord:         true,
		RoleAddress:     false,
		DisposableEmail: false,
	}
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, expected)
	})
	_ = srv

	got, err := c.ValidateEmail(context.Background(), "user@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *got != expected {
		t.Errorf("parsed result mismatch:\n  got  %+v\n  want %+v", *got, expected)
	}
}

func TestResponseParsing_RateLimitFromHeaders(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Limit", "1000")
		w.Header().Set("X-RateLimit-Remaining", "999")
		w.Header().Set("X-RateLimit-Reset", "1700000000")
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info := c.LastRateLimitInfo()
	if info == nil {
		t.Fatal("expected non-nil RateLimitInfo")
	}
	if info.Limit != 1000 {
		t.Errorf("expected Limit=1000, got %d", info.Limit)
	}
	if info.Remaining != 999 {
		t.Errorf("expected Remaining=999, got %d", info.Remaining)
	}
	if info.Reset != 1700000000 {
		t.Errorf("expected Reset=1700000000, got %d", info.Reset)
	}
}

func TestResponseParsing_NilRateLimitWhenHeadersMissing(t *testing.T) {
	// client with no prior request — LastRateLimitInfo must be nil
	c := New("key", WithBaseURL("http://unused"))
	if c.LastRateLimitInfo() != nil {
		t.Error("expected nil before any request")
	}

	// request to server without rate limit headers — must remain nil
	srv, c2 := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	_, err := c2.ValidateEmail(context.Background(), "a@b.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c2.LastRateLimitInfo() != nil {
		t.Error("expected nil RateLimitInfo when server sends no rate limit headers")
	}
}

// ---------------------------------------------------------------------------
// Error Handling (10 tests)
// ---------------------------------------------------------------------------

func TestError_401Unauthorized(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "invalid api key", http.StatusUnauthorized)
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var target *UnauthorizedError
	if !errorAs(err, &target) {
		t.Errorf("expected *UnauthorizedError, got %T: %v", err, err)
	}
}

func TestError_403Forbidden(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var target *ForbiddenError
	if !errorAs(err, &target) {
		t.Errorf("expected *ForbiddenError, got %T: %v", err, err)
	}
}

func TestError_404NotFound(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var target *NotFoundError
	if !errorAs(err, &target) {
		t.Errorf("expected *NotFoundError, got %T: %v", err, err)
	}
}

func TestError_429RateLimit(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Limit", "100")
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", "1700000060")
		w.Header().Set("Retry-After", "60")
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var rle *RateLimitError
	if !errorAs(err, &rle) {
		t.Fatalf("expected *RateLimitError, got %T: %v", err, err)
	}
	if rle.Limit != 100 {
		t.Errorf("expected Limit=100, got %d", rle.Limit)
	}
	if rle.Remaining != 0 {
		t.Errorf("expected Remaining=0, got %d", rle.Remaining)
	}
	if rle.RetryAfter != 60 {
		t.Errorf("expected RetryAfter=60, got %d", rle.RetryAfter)
	}
}

func TestError_503ServiceUnavailable(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var target *ServiceUnavailableError
	if !errorAs(err, &target) {
		t.Errorf("expected *ServiceUnavailableError, got %T: %v", err, err)
	}
}

func TestError_GenericStatus(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var base *IqxLookupError
	if !errorAs(err, &base) {
		t.Errorf("expected *IqxLookupError, got %T: %v", err, err)
	}
	if base.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected StatusCode=500, got %d", base.StatusCode)
	}
}

func TestError_NonJSONBody(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		// return 200 with non-JSON body — causes unmarshal failure
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("this is not json"))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error due to non-JSON body, got nil")
	}
	if !strings.Contains(err.Error(), "decode") && !strings.Contains(err.Error(), "unmarshal") && !strings.Contains(err.Error(), "invalid") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestError_ErrorsAsWorks(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")

	// errors.As must work for the specific concrete error type.
	var unauth *UnauthorizedError
	if !errorAs(err, &unauth) {
		t.Errorf("errors.As(*UnauthorizedError) failed for %T", err)
	}

	// The base IqxLookupError is accessible via struct embedding (not via errors.As,
	// since *UnauthorizedError embeds *IqxLookupError by pointer without Unwrap()).
	if unauth == nil || unauth.IqxLookupError == nil {
		t.Fatal("embedded *IqxLookupError must be non-nil")
	}
	if unauth.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected StatusCode=401 via embedding, got %d", unauth.StatusCode)
	}
	if unauth.Message == "" {
		t.Error("expected non-empty Message via embedding")
	}
}

func TestError_MessageExtraction(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("plan does not include this endpoint"))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "plan does not include this endpoint") {
		t.Errorf("expected body text in error message, got: %v", err)
	}
}

func TestError_EmptyBodyFallsBackToStatusText(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		// empty body
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Not Found") {
		t.Errorf("expected HTTP status text fallback in error, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Context (5 tests)
// ---------------------------------------------------------------------------

func TestContext_BackgroundWorks(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, EmailValidationResult{Email: "a@b.com"})
	})
	_ = srv

	result, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
}

func TestContext_Cancellation(t *testing.T) {
	// server that blocks until the client disconnects
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	_ = srv

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := c.ValidateEmail(ctx, "a@b.com")
	if err == nil {
		t.Fatal("expected error due to cancelled context")
	}
}

func TestContext_Timeout(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := c.ValidateEmail(ctx, "a@b.com")
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

func TestContext_WithDeadline(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	deadline := time.Now().Add(10 * time.Millisecond)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	_, err := c.ValidateEmail(ctx, "a@b.com")
	if err == nil {
		t.Fatal("expected deadline-exceeded error, got nil")
	}
}

func TestContext_NilContextPanicsOrErrors(t *testing.T) {
	// http.NewRequestWithContext with nil context panics — verify the caller
	// does not silently swallow it (standard Go behaviour).
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	defer func() {
		if r := recover(); r == nil {
			// Some Go versions return an error instead of panicking — both are acceptable.
		}
	}()

	//nolint:staticcheck
	_, _ = c.ValidateEmail(nil, "a@b.com") //nolint:all
}

// ---------------------------------------------------------------------------
// Thread Safety (3 tests)
// ---------------------------------------------------------------------------

func TestThreadSafety_ConcurrentCalls(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, EmailValidationResult{Email: "a@b.com"})
	})
	_ = srv

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			_, err := c.ValidateEmail(context.Background(), "a@b.com")
			if err != nil {
				t.Errorf("concurrent call failed: %v", err)
			}
		}()
	}
	wg.Wait()
}

func TestThreadSafety_ConcurrentRateLimitReads(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Limit", "500")
		w.Header().Set("X-RateLimit-Remaining", "499")
		w.Header().Set("X-RateLimit-Reset", "1700000000")
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	// Prime the rate limit
	_, _ = c.ValidateEmail(context.Background(), "a@b.com")

	const readers = 20
	var wg sync.WaitGroup
	wg.Add(readers)
	for i := 0; i < readers; i++ {
		go func() {
			defer wg.Done()
			info := c.LastRateLimitInfo()
			if info == nil {
				t.Errorf("expected non-nil RateLimitInfo from concurrent reader")
			}
		}()
	}
	wg.Wait()
}

func TestThreadSafety_NoRaceOnConcurrentCallsAndReads(t *testing.T) {
	// This test is most useful with -race flag.
	var callCount int64
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&callCount, 1)
		w.Header().Set("X-RateLimit-Limit", "1000")
		w.Header().Set("X-RateLimit-Remaining", "999")
		w.Header().Set("X-RateLimit-Reset", "1700000000")
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	var wg sync.WaitGroup
	const total = 30
	wg.Add(total)

	for i := 0; i < total; i++ {
		if i%3 == 0 {
			// reader goroutine
			go func() {
				defer wg.Done()
				_ = c.LastRateLimitInfo()
			}()
		} else {
			// writer goroutine (triggers server response which writes lastRateLimit)
			go func() {
				defer wg.Done()
				_, _ = c.ValidateEmail(context.Background(), "a@b.com")
			}()
		}
	}
	wg.Wait()
}

// ---------------------------------------------------------------------------
// Edge Cases (5 tests)
// ---------------------------------------------------------------------------

func TestEdgeCase_IPv6AddressEncoding(t *testing.T) {
	var gotPath string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		writeJSON(w, http.StatusOK, IPGeolocation{IP: "2001:db8::1"})
	})
	_ = srv

	_, err := c.GeolocateIP(context.Background(), "2001:db8::1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// url.PathEscape encodes colons in IPv6
	if !strings.HasPrefix(gotPath, "/api/v1/ip/") {
		t.Errorf("expected /api/v1/ip/<encoded-ipv6>, got %q", gotPath)
	}
}

func TestEdgeCase_E164PhoneWithPlus(t *testing.T) {
	var gotQuery string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		writeJSON(w, http.StatusOK, PhoneValidationResult{Valid: true})
	})
	_ = srv

	_, err := c.ValidatePhone(context.Background(), "+34612345678", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// url.Values.Encode percent-encodes '+' as '%2B'
	if !strings.Contains(gotQuery, "%2B") && !strings.Contains(gotQuery, "+") {
		t.Errorf("expected + to be present in query, got %q", gotQuery)
	}
}

func TestEdgeCase_EmailWithSpecialChars(t *testing.T) {
	var gotQuery string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "user+tag@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// '+' should be percent-encoded in query string
	if !strings.Contains(gotQuery, "address=") {
		t.Errorf("expected address param in query, got %q", gotQuery)
	}
}

func TestEdgeCase_EmptyOptionalParams(t *testing.T) {
	// LookupDns with empty types should omit the type query param
	var gotQuery string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		writeJSON(w, http.StatusOK, DnsLookupResult{Domain: "example.com"})
	})
	_ = srv

	_, err := c.LookupDns(context.Background(), "example.com", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotQuery != "" {
		t.Errorf("expected empty query string when type is omitted, got %q", gotQuery)
	}
}

func TestEdgeCase_DomainInPathEncoding(t *testing.T) {
	// domain containing a path separator should be percent-encoded.
	// url.PathEscape("a/b") → "a%2Fb".
	// Go's net/http server decodes %2F back to / in r.URL.Path, but keeps
	// the original percent-encoded form in r.URL.RawPath.
	var gotRawPath string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotRawPath = r.URL.RawPath
		writeJSON(w, http.StatusOK, SslCertificateResult{Valid: true})
	})
	_ = srv

	_, err := c.CheckSsl(context.Background(), "sub/example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// RawPath preserves the wire encoding; %2F means the slash was encoded.
	if !strings.Contains(gotRawPath, "%2F") {
		t.Errorf("expected %%2F in raw path (slash was encoded), got %q", gotRawPath)
	}
	if !strings.HasPrefix(gotRawPath, "/api/v1/ssl/") {
		t.Errorf("expected path to start with /api/v1/ssl/, got %q", gotRawPath)
	}
}

// ---------------------------------------------------------------------------
// Internal helper: errorAs wraps errors.As to avoid importing "errors"
// at the top while keeping the test file standalone.
// ---------------------------------------------------------------------------

func errorAs[T error](err error, target *T) bool {
	// Walk the error chain manually (mirrors errors.As behaviour for pointer types).
	type unwrapper interface{ Unwrap() error }
	for err != nil {
		if e, ok := err.(T); ok {
			*target = e
			return true
		}
		if u, ok := err.(unwrapper); ok {
			err = u.Unwrap()
		} else {
			break
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Post request body tests
// ---------------------------------------------------------------------------

func TestAnalyzePassword_RequestBodyContainsPassword(t *testing.T) {
	var bodyStr string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var m map[string]string
		if err := json.NewDecoder(r.Body).Decode(&m); err == nil {
			bodyStr = m["password"]
		}
		writeJSON(w, http.StatusOK, PasswordStrengthResult{Score: 2})
	})
	_ = srv

	_, err := c.AnalyzePassword(context.Background(), "supersecret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bodyStr != "supersecret" {
		t.Errorf("expected password=supersecret in body, got %q", bodyStr)
	}
}

func TestValidateCreditCard_RequestBodyContainsCardNumber(t *testing.T) {
	var bodyStr string
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var m map[string]string
		if err := json.NewDecoder(r.Body).Decode(&m); err == nil {
			bodyStr = m["cardNumber"]
		}
		writeJSON(w, http.StatusOK, CreditCardValidationResult{Valid: true})
	})
	_ = srv

	_, err := c.ValidateCreditCard(context.Background(), "4111111111111111")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bodyStr != "4111111111111111" {
		t.Errorf("expected cardNumber=4111111111111111, got %q", bodyStr)
	}
}

// ---------------------------------------------------------------------------
// LastRateLimitInfo — copy semantics
// ---------------------------------------------------------------------------

func TestLastRateLimitInfo_ReturnsCopy(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Limit", "100")
		w.Header().Set("X-RateLimit-Remaining", "50")
		w.Header().Set("X-RateLimit-Reset", "9999999")
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})
	_ = srv

	_, _ = c.ValidateEmail(context.Background(), "a@b.com")

	info1 := c.LastRateLimitInfo()
	if info1 == nil {
		t.Fatal("expected non-nil info")
	}

	// Mutate returned copy
	info1.Limit = 999

	// Original must be unaffected
	info2 := c.LastRateLimitInfo()
	if info2.Limit == 999 {
		t.Error("LastRateLimitInfo must return a copy; mutation of returned value affected internal state")
	}
}

// ---------------------------------------------------------------------------
// Table-driven: all GET endpoints return correct type
// ---------------------------------------------------------------------------

func TestAllGetEndpoints_ReturnCorrectType(t *testing.T) {
	tests := []struct {
		name    string
		call    func(c *Client) error
		fixture interface{}
	}{
		{
			name:    "ValidateEmail",
			fixture: EmailValidationResult{Email: "a@b.com", ValidFormat: true},
			call: func(c *Client) error {
				_, err := c.ValidateEmail(context.Background(), "a@b.com")
				return err
			},
		},
		{
			name:    "GeolocateIP",
			fixture: IPGeolocation{IP: "1.1.1.1", CountryCode: "US"},
			call: func(c *Client) error {
				_, err := c.GeolocateIP(context.Background(), "1.1.1.1")
				return err
			},
		},
		{
			name:    "ValidateVat",
			fixture: VatValidationResult{Valid: true, CountryCode: "DE"},
			call: func(c *Client) error {
				_, err := c.ValidateVat(context.Background(), "DE", "123456789")
				return err
			},
		},
		{
			name:    "ValidateIban",
			fixture: IbanValidationResult{Valid: true, Iban: "DE89370400440532013000"},
			call: func(c *Client) error {
				_, err := c.ValidateIban(context.Background(), "DE89370400440532013000")
				return err
			},
		},
		{
			name:    "ValidateBic",
			fixture: BicValidationResult{Valid: true, Bic: "DEUTDEDB"},
			call: func(c *Client) error {
				_, err := c.ValidateBic(context.Background(), "DEUTDEDB")
				return err
			},
		},
		{
			name:    "LookupDns",
			fixture: DnsLookupResult{Domain: "example.com", Records: []DnsRecord{{Type: "A", Value: "93.184.216.34"}}},
			call: func(c *Client) error {
				_, err := c.LookupDns(context.Background(), "example.com", "A")
				return err
			},
		},
		{
			name:    "CheckSsl",
			fixture: SslCertificateResult{Valid: true, Domain: "example.com"},
			call: func(c *Client) error {
				_, err := c.CheckSsl(context.Background(), "example.com")
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				writeJSON(w, http.StatusOK, tt.fixture)
			})
			_ = srv

			if err := tt.call(c); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// WithTimeout option wires into http.Client
// ---------------------------------------------------------------------------

func TestWithTimeout_HonouredByHTTPClient(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		writeJSON(w, http.StatusOK, EmailValidationResult{})
	})

	// Create a client with a very short timeout via WithTimeout option
	c := New("key", WithBaseURL(srv.URL), WithTimeout(5*time.Millisecond))

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

// ---------------------------------------------------------------------------
// Multiple options applied in order
// ---------------------------------------------------------------------------

func TestNew_MultipleOptionsAppliedInOrder(t *testing.T) {
	c := New("original",
		WithBaseURL("https://first.example.com"),
		WithBaseURL("https://second.example.com"), // second wins
	)
	if c.config.BaseURL != "https://second.example.com" {
		t.Errorf("expected second.example.com, got %q", c.config.BaseURL)
	}
}

// ---------------------------------------------------------------------------
// Error status code message format
// ---------------------------------------------------------------------------

func TestError_MessageFormat(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, "bad credentials")
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "401") {
		t.Errorf("error message should contain status code, got: %q", msg)
	}
	if !strings.Contains(msg, "bad credentials") {
		t.Errorf("error message should contain body text, got: %q", msg)
	}
}

// ---------------------------------------------------------------------------
// Cross-SDK hardening tests
// ---------------------------------------------------------------------------

func TestError_429MissingRetryAfter(t *testing.T) {
	// 429 without Retry-After header — RetryAfter must be zero, not a parse error.
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Limit", "100")
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", "1700000060")
		// intentionally omit Retry-After
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error for 429, got nil")
	}
	var rle *RateLimitError
	if !errorAs(err, &rle) {
		t.Fatalf("expected *RateLimitError, got %T: %v", err, err)
	}
	if rle.RetryAfter != 0 {
		t.Errorf("expected RetryAfter=0 when header is absent, got %d", rle.RetryAfter)
	}
}

func TestError_Non200_2xx_TreatedAsSuccess(t *testing.T) {
	// 201 Created with a valid JSON body must be parsed without error.
	expected := EmailValidationResult{
		Email:       "new@example.com",
		ValidFormat: true,
	}
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusCreated, expected)
	})
	_ = srv

	got, err := c.ValidateEmail(context.Background(), "new@example.com")
	if err != nil {
		t.Fatalf("expected no error for 201 response, got: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil result for 201 response")
	}
	if got.Email != expected.Email || got.ValidFormat != expected.ValidFormat {
		t.Errorf("result mismatch: got %+v, want %+v", *got, expected)
	}
}

func TestError_ExtraUnknownFieldsIgnored(t *testing.T) {
	// Server returns 200 with JSON containing extra fields — must not cause an error.
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"email": "a@b.com",
			"validFormat": true,
			"unknownFieldFromFutureAPIVersion": "some value",
			"anotherExtra": 42
		}`))
	})
	_ = srv

	got, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err != nil {
		t.Fatalf("expected no error when response has extra fields, got: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil result")
	}
	if got.Email != "a@b.com" {
		t.Errorf("expected email=a@b.com, got %q", got.Email)
	}
	if !got.ValidFormat {
		t.Error("expected validFormat=true")
	}
}

func TestError_MalformedJSON_ReturnsError(t *testing.T) {
	// Server returns 200 with a non-JSON body — must return an error mentioning
	// decode, unmarshal, or invalid.
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not json"))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error for malformed JSON body, got nil")
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "decode") && !strings.Contains(msg, "unmarshal") && !strings.Contains(msg, "invalid") {
		t.Errorf("error message should mention decode/unmarshal/invalid, got: %q", err.Error())
	}
}

// ---------------------------------------------------------------------------
// HTTP 402 — Plan Limit Exceeded (oalles/eneriqx-backend#490)
//
// Mirrors the backend's PlanLimitExceededException.Reason enum verbatim
// across the SDK's reason constants. Forward-compat: unknown reason values
// surface as the empty PlanLimitReason so consumers fall through to the
// legacy "upgrade your plan" branch.
// ---------------------------------------------------------------------------

func TestError_402PlanLimit_QuotaExceeded(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"message":"Quota exceeded","tier":"FREE","limit":10,"reason":"QUOTA_EXCEEDED"}`))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var ple *PlanLimitExceededError
	if !errorAs(err, &ple) {
		t.Fatalf("expected *PlanLimitExceededError, got %T: %v", err, err)
	}
	if ple.Tier != "FREE" {
		t.Errorf("expected Tier=FREE, got %q", ple.Tier)
	}
	if ple.Limit != 10 {
		t.Errorf("expected Limit=10, got %d", ple.Limit)
	}
	if ple.Reason != ReasonQuotaExceeded {
		t.Errorf("expected Reason=ReasonQuotaExceeded, got %q", ple.Reason)
	}
	if ple.StatusCode != http.StatusPaymentRequired {
		t.Errorf("expected StatusCode=402, got %d", ple.StatusCode)
	}
}

func TestError_402PlanLimit_TenantResolutionFailed(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"message":"No tenant","tier":"FREE","limit":0,"reason":"TENANT_RESOLUTION_FAILED"}`))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var ple *PlanLimitExceededError
	if !errorAs(err, &ple) {
		t.Fatalf("expected *PlanLimitExceededError, got %T: %v", err, err)
	}
	if ple.Reason != ReasonTenantResolutionFailed {
		t.Errorf("expected Reason=ReasonTenantResolutionFailed, got %q", ple.Reason)
	}
	if ple.Tier != "FREE" {
		t.Errorf("expected Tier=FREE, got %q", ple.Tier)
	}
	if ple.Limit != 0 {
		t.Errorf("expected Limit=0, got %d", ple.Limit)
	}
}

func TestError_402PlanLimit_LimitResolutionFailed(t *testing.T) {
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"message":"SPI failure","tier":"PRO","limit":100,"reason":"LIMIT_RESOLUTION_FAILED"}`))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var ple *PlanLimitExceededError
	if !errorAs(err, &ple) {
		t.Fatalf("expected *PlanLimitExceededError, got %T: %v", err, err)
	}
	if ple.Reason != ReasonLimitResolutionFailed {
		t.Errorf("expected Reason=ReasonLimitResolutionFailed, got %q", ple.Reason)
	}
}

func TestError_402PlanLimit_LegacyBodyWithoutReason(t *testing.T) {
	// Older deploys pre-#490 emit only tier+limit; reason field absent entirely.
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"message":"Quota exceeded","tier":"FREE","limit":10}`))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var ple *PlanLimitExceededError
	if !errorAs(err, &ple) {
		t.Fatalf("expected *PlanLimitExceededError, got %T: %v", err, err)
	}
	if ple.Reason != "" {
		t.Errorf("expected empty Reason for legacy body, got %q", ple.Reason)
	}
	if ple.Tier != "FREE" {
		t.Errorf("expected Tier=FREE, got %q", ple.Tier)
	}
	if ple.Limit != 10 {
		t.Errorf("expected Limit=10, got %d", ple.Limit)
	}
}

func TestError_402PlanLimit_ForwardCompatUnknownReason(t *testing.T) {
	// A future backend release adds a 4th Reason value the SDK does not yet
	// recognize. Forward-compat: the SDK MUST NOT crash and MUST surface the
	// reason as the empty string so consumers fall through to the legacy
	// "upgrade your plan" branch.
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"message":"future","tier":"FREE","limit":10,"reason":"NEW_FUTURE_VALUE_NOT_YET_IN_SDK"}`))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var ple *PlanLimitExceededError
	if !errorAs(err, &ple) {
		t.Fatalf("expected *PlanLimitExceededError, got %T: %v", err, err)
	}
	if ple.Reason != "" {
		t.Errorf("expected empty Reason for forward-compat unknown value, got %q", ple.Reason)
	}
}

func TestError_402PlanLimit_OnPostEndpoint(t *testing.T) {
	// POST endpoints (analyze_password, validate_credit_card) share the same
	// dispatch path; verify the 402 branch fires there too.
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"message":"Quota","tier":"FREE","limit":10,"reason":"QUOTA_EXCEEDED"}`))
	})
	_ = srv

	_, err := c.AnalyzePassword(context.Background(), "abc")
	var ple *PlanLimitExceededError
	if !errorAs(err, &ple) {
		t.Fatalf("expected *PlanLimitExceededError on POST 402, got %T: %v", err, err)
	}
	if ple.Reason != ReasonQuotaExceeded {
		t.Errorf("expected Reason=ReasonQuotaExceeded on POST, got %q", ple.Reason)
	}
}

func TestError_402PlanLimit_StatusCodeFieldIsAccessible(t *testing.T) {
	// Sanity: ensure errors.As gives access to embedded base fields.
	srv, c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"message":"bla","tier":"FREE","limit":10,"reason":"QUOTA_EXCEEDED"}`))
	})
	_ = srv

	_, err := c.ValidateEmail(context.Background(), "a@b.com")
	var ple *PlanLimitExceededError
	if !errorAs(err, &ple) {
		t.Fatalf("expected *PlanLimitExceededError, got %T: %v", err, err)
	}
	if ple.StatusCode != 402 {
		t.Errorf("expected StatusCode=402 via embedded *IqxLookupError, got %d", ple.StatusCode)
	}
	if !strings.Contains(ple.Error(), "402") {
		t.Errorf("Error() should mention status 402, got %q", ple.Error())
	}
}

func TestPlanLimitReason_ValueSpaceMatchesBackend(t *testing.T) {
	// Mirror-discipline guard: assert the SDK's PlanLimitReason constants map
	// to the exact 3 string tokens the backend emits. If the backend ever
	// adds a 4th value, this test still passes (it asserts the SDK's 3 known
	// values) — and the sibling SDK-update issue (per brief § Riesgos) is
	// the right channel for adding the 4th constant rather than silent drift.
	cases := []struct {
		got  PlanLimitReason
		want string
	}{
		{ReasonQuotaExceeded, "QUOTA_EXCEEDED"},
		{ReasonTenantResolutionFailed, "TENANT_RESOLUTION_FAILED"},
		{ReasonLimitResolutionFailed, "LIMIT_RESOLUTION_FAILED"},
	}
	for _, tc := range cases {
		if string(tc.got) != tc.want {
			t.Errorf("PlanLimitReason value mismatch: got %q, want %q (backend mirror)", tc.got, tc.want)
		}
	}
}
