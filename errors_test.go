package iqxlookup

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// IqxLookupError (base type)
// ---------------------------------------------------------------------------

func TestIqxLookupError_ErrorMessage(t *testing.T) {
	err := &IqxLookupError{StatusCode: 500, Message: "internal failure"}
	got := err.Error()
	if !strings.Contains(got, "500") {
		t.Errorf("expected status code in message, got: %q", got)
	}
	if !strings.Contains(got, "internal failure") {
		t.Errorf("expected message text, got: %q", got)
	}
}

func TestIqxLookupError_ImplementsError(t *testing.T) {
	var _ error = &IqxLookupError{}
}

func TestIqxLookupError_ZeroValue(t *testing.T) {
	err := &IqxLookupError{}
	// Must not panic and must return a string
	got := err.Error()
	if got == "" {
		t.Error("Error() should return a non-empty string even for zero-value struct")
	}
}

// ---------------------------------------------------------------------------
// UnauthorizedError
// ---------------------------------------------------------------------------

func TestUnauthorizedError_ErrorMessage(t *testing.T) {
	err := &UnauthorizedError{IqxLookupError: &IqxLookupError{StatusCode: 401, Message: "bad api key"}}
	got := err.Error()
	if !strings.Contains(got, "401") {
		t.Errorf("expected 401 in message, got: %q", got)
	}
	if !strings.Contains(got, "bad api key") {
		t.Errorf("expected message text, got: %q", got)
	}
}

func TestUnauthorizedError_ImplementsError(t *testing.T) {
	var _ error = &UnauthorizedError{}
}

func TestUnauthorizedError_EmbeddedBaseIsAccessible(t *testing.T) {
	base := &IqxLookupError{StatusCode: 401, Message: "unauthorized"}
	err := &UnauthorizedError{IqxLookupError: base}
	if err.StatusCode != 401 {
		t.Errorf("expected StatusCode=401 via embedding, got %d", err.StatusCode)
	}
	if err.Message != "unauthorized" {
		t.Errorf("expected Message=unauthorized via embedding, got %q", err.Message)
	}
}

// ---------------------------------------------------------------------------
// ForbiddenError
// ---------------------------------------------------------------------------

func TestForbiddenError_ErrorMessage(t *testing.T) {
	err := &ForbiddenError{IqxLookupError: &IqxLookupError{StatusCode: 403, Message: "access denied"}}
	got := err.Error()
	if !strings.Contains(got, "403") {
		t.Errorf("expected 403 in message, got: %q", got)
	}
}

func TestForbiddenError_ImplementsError(t *testing.T) {
	var _ error = &ForbiddenError{}
}

func TestForbiddenError_EmbeddedBaseIsAccessible(t *testing.T) {
	base := &IqxLookupError{StatusCode: 403, Message: "forbidden"}
	err := &ForbiddenError{IqxLookupError: base}
	if err.StatusCode != 403 {
		t.Errorf("expected StatusCode=403, got %d", err.StatusCode)
	}
}

// ---------------------------------------------------------------------------
// NotFoundError
// ---------------------------------------------------------------------------

func TestNotFoundError_ErrorMessage(t *testing.T) {
	err := &NotFoundError{IqxLookupError: &IqxLookupError{StatusCode: 404, Message: "resource not found"}}
	got := err.Error()
	if !strings.Contains(got, "404") {
		t.Errorf("expected 404 in message, got: %q", got)
	}
	if !strings.Contains(got, "resource not found") {
		t.Errorf("expected message text, got: %q", got)
	}
}

func TestNotFoundError_ImplementsError(t *testing.T) {
	var _ error = &NotFoundError{}
}

// ---------------------------------------------------------------------------
// ServiceUnavailableError
// ---------------------------------------------------------------------------

func TestServiceUnavailableError_ErrorMessage(t *testing.T) {
	err := &ServiceUnavailableError{IqxLookupError: &IqxLookupError{StatusCode: 503, Message: "down for maintenance"}}
	got := err.Error()
	if !strings.Contains(got, "503") {
		t.Errorf("expected 503 in message, got: %q", got)
	}
}

func TestServiceUnavailableError_ImplementsError(t *testing.T) {
	var _ error = &ServiceUnavailableError{}
}

// ---------------------------------------------------------------------------
// RateLimitError
// ---------------------------------------------------------------------------

func TestRateLimitError_ErrorMessage(t *testing.T) {
	err := &RateLimitError{
		IqxLookupError: &IqxLookupError{StatusCode: 429, Message: "too many requests"},
		Limit:          100,
		Remaining:      0,
		Reset:          1700000060,
		RetryAfter:     60,
	}
	got := err.Error()
	if !strings.Contains(got, "429") {
		t.Errorf("expected 429 in message, got: %q", got)
	}
	if !strings.Contains(got, "too many requests") {
		t.Errorf("expected message text, got: %q", got)
	}
}

func TestRateLimitError_ImplementsError(t *testing.T) {
	var _ error = &RateLimitError{}
}

func TestRateLimitError_Fields(t *testing.T) {
	err := &RateLimitError{
		IqxLookupError: &IqxLookupError{StatusCode: 429, Message: "rate limited"},
		Limit:          500,
		Remaining:      0,
		Reset:          1700001000,
		RetryAfter:     120,
	}
	if err.Limit != 500 {
		t.Errorf("expected Limit=500, got %d", err.Limit)
	}
	if err.Remaining != 0 {
		t.Errorf("expected Remaining=0, got %d", err.Remaining)
	}
	if err.Reset != 1700001000 {
		t.Errorf("expected Reset=1700001000, got %d", err.Reset)
	}
	if err.RetryAfter != 120 {
		t.Errorf("expected RetryAfter=120, got %d", err.RetryAfter)
	}
}

func TestRateLimitError_EmbeddedBaseIsAccessible(t *testing.T) {
	base := &IqxLookupError{StatusCode: 429, Message: "rate limited"}
	err := &RateLimitError{IqxLookupError: base, RetryAfter: 30}
	if err.StatusCode != 429 {
		t.Errorf("expected StatusCode=429 via embedding, got %d", err.StatusCode)
	}
}

// ---------------------------------------------------------------------------
// PlanLimitExceededError (HTTP 402)
// ---------------------------------------------------------------------------

func TestPlanLimitExceededError_ErrorMessage(t *testing.T) {
	err := &PlanLimitExceededError{
		IqxLookupError: &IqxLookupError{StatusCode: 402, Message: "quota exceeded"},
		Tier:           "FREE",
		Limit:          10,
		Reason:         ReasonQuotaExceeded,
	}
	got := err.Error()
	if !strings.Contains(got, "402") {
		t.Errorf("expected 402 in error message, got: %q", got)
	}
	if !strings.Contains(got, "quota exceeded") {
		t.Errorf("expected message text, got: %q", got)
	}
}

func TestPlanLimitExceededError_ImplementsError(t *testing.T) {
	var _ error = &PlanLimitExceededError{}
}

func TestPlanLimitExceededError_Fields(t *testing.T) {
	err := &PlanLimitExceededError{
		IqxLookupError: &IqxLookupError{StatusCode: 402, Message: "no tenant"},
		Tier:           "FREE",
		Limit:          0,
		Reason:         ReasonTenantResolutionFailed,
	}
	if err.Tier != "FREE" {
		t.Errorf("expected Tier=FREE, got %q", err.Tier)
	}
	if err.Limit != 0 {
		t.Errorf("expected Limit=0, got %d", err.Limit)
	}
	if err.Reason != ReasonTenantResolutionFailed {
		t.Errorf("expected Reason=TenantResolutionFailed, got %q", err.Reason)
	}
}

func TestPlanLimitExceededError_LegacyReasonIsEmpty(t *testing.T) {
	// Older backend deploys pre-#490 don't emit reason; the dispatcher
	// surfaces that as the empty PlanLimitReason.
	err := &PlanLimitExceededError{
		IqxLookupError: &IqxLookupError{StatusCode: 402, Message: "quota"},
		Tier:           "FREE",
		Limit:          10,
	}
	if err.Reason != "" {
		t.Errorf("expected empty Reason for legacy body, got %q", err.Reason)
	}
}

func TestPlanLimitExceededError_EmbeddedBaseIsAccessible(t *testing.T) {
	base := &IqxLookupError{StatusCode: 402, Message: "plan limit"}
	err := &PlanLimitExceededError{IqxLookupError: base, Tier: "FREE", Limit: 10}
	if err.StatusCode != 402 {
		t.Errorf("expected StatusCode=402 via embedding, got %d", err.StatusCode)
	}
}

func TestPlanLimitReason_KnownConstantsCarryBackendTokens(t *testing.T) {
	// Mirror-discipline guard duplicated here so the errors_test suite is
	// self-contained for the contract.
	if string(ReasonQuotaExceeded) != "QUOTA_EXCEEDED" {
		t.Errorf("ReasonQuotaExceeded drift: %q", ReasonQuotaExceeded)
	}
	if string(ReasonTenantResolutionFailed) != "TENANT_RESOLUTION_FAILED" {
		t.Errorf("ReasonTenantResolutionFailed drift: %q", ReasonTenantResolutionFailed)
	}
	if string(ReasonLimitResolutionFailed) != "LIMIT_RESOLUTION_FAILED" {
		t.Errorf("ReasonLimitResolutionFailed drift: %q", ReasonLimitResolutionFailed)
	}
}

// ---------------------------------------------------------------------------
// Type-assertion and errors.As compatibility
// ---------------------------------------------------------------------------

func TestErrorTypes_TypeAssertions(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{"UnauthorizedError", &UnauthorizedError{IqxLookupError: &IqxLookupError{StatusCode: 401}}},
		{"PlanLimitExceededError", &PlanLimitExceededError{IqxLookupError: &IqxLookupError{StatusCode: 402, Message: "quota"}, Tier: "FREE", Limit: 10, Reason: ReasonQuotaExceeded}},
		{"ForbiddenError", &ForbiddenError{IqxLookupError: &IqxLookupError{StatusCode: 403}}},
		{"NotFoundError", &NotFoundError{IqxLookupError: &IqxLookupError{StatusCode: 404}}},
		{"RateLimitError", &RateLimitError{IqxLookupError: &IqxLookupError{StatusCode: 429}}},
		{"ServiceUnavailableError", &ServiceUnavailableError{IqxLookupError: &IqxLookupError{StatusCode: 503}}},
		{"IqxLookupError", &IqxLookupError{StatusCode: 500}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() == "" {
				t.Error("Error() returned empty string")
			}
		})
	}
}

func TestErrorTypes_DistinctTypes(t *testing.T) {
	// Ensure specific subtypes are not accidentally the same type at runtime
	unauth := &UnauthorizedError{IqxLookupError: &IqxLookupError{StatusCode: 401}}
	forbidden := &ForbiddenError{IqxLookupError: &IqxLookupError{StatusCode: 403}}

	var asUnauth *UnauthorizedError
	if errorAs(error(forbidden), &asUnauth) {
		t.Error("ForbiddenError should not be assertable as UnauthorizedError")
	}
	if !errorAs(error(unauth), &asUnauth) {
		t.Error("UnauthorizedError should be assertable as UnauthorizedError")
	}
}

// ---------------------------------------------------------------------------
// Error message format consistency
// ---------------------------------------------------------------------------

func TestErrorMessageFormat_ContainsPrefixAndCode(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantCode   string
		wantPrefix string
	}{
		{
			name:       "401",
			err:        &UnauthorizedError{IqxLookupError: &IqxLookupError{StatusCode: 401, Message: "invalid key"}},
			wantCode:   "401",
			wantPrefix: "iqx-lookup",
		},
		{
			name:       "403",
			err:        &ForbiddenError{IqxLookupError: &IqxLookupError{StatusCode: 403, Message: "no permission"}},
			wantCode:   "403",
			wantPrefix: "iqx-lookup",
		},
		{
			name:       "404",
			err:        &NotFoundError{IqxLookupError: &IqxLookupError{StatusCode: 404, Message: "not found"}},
			wantCode:   "404",
			wantPrefix: "iqx-lookup",
		},
		{
			name:       "429",
			err:        &RateLimitError{IqxLookupError: &IqxLookupError{StatusCode: 429, Message: "too many"}},
			wantCode:   "429",
			wantPrefix: "iqx-lookup",
		},
		{
			name:       "503",
			err:        &ServiceUnavailableError{IqxLookupError: &IqxLookupError{StatusCode: 503, Message: "unavailable"}},
			wantCode:   "503",
			wantPrefix: "iqx-lookup",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := tt.err.Error()
			if !strings.Contains(msg, tt.wantCode) {
				t.Errorf("expected %q in error message, got: %q", tt.wantCode, msg)
			}
			if !strings.Contains(msg, tt.wantPrefix) {
				t.Errorf("expected prefix %q in error message, got: %q", tt.wantPrefix, msg)
			}
		})
	}
}
