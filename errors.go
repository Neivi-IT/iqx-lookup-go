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

// PlanLimitReason classifies why the plan-limit gate rejected a request
// (HTTP 402). It mirrors the backend's `PlanLimitExceededException.Reason`
// enum verbatim (oalles/eneriqx-backend, #490).
//
// Go has no first-class enum; this string-typed alias plus the named
// constants below is the idiomatic equivalent.
//
// Branch on this value to surface accurate UX — for example
// `ReasonTenantResolutionFailed` is a misconfigured caller, not a
// legitimate quota overrun.
//
// Forward-compat: when the backend emits a value the SDK does not yet
// recognize, the dispatcher surfaces it as the empty string ("") so
// consumers fall through to the legacy "upgrade your plan" branch.
type PlanLimitReason string

const (
	// ReasonQuotaExceeded — caller has legitimately exceeded their plan quota.
	ReasonQuotaExceeded PlanLimitReason = "QUOTA_EXCEEDED"
	// ReasonTenantResolutionFailed — request reached the plan-limit gate with
	// no resolvable tenant context (misconfigured caller, not a quota overrun).
	ReasonTenantResolutionFailed PlanLimitReason = "TENANT_RESOLUTION_FAILED"
	// ReasonLimitResolutionFailed — backend SPI failure resolving the limit
	// (likely safe to retry after backoff).
	ReasonLimitResolutionFailed PlanLimitReason = "LIMIT_RESOLUTION_FAILED"
)

// PlanLimitExceededError indicates the plan-limit gate rejected the request
// (HTTP 402). The caller's `Tier` and quota `Limit` are populated when the
// backend emits them in the response body.
//
// `Reason` is the empty string ("") when:
//   - the backend did not emit a `reason` field (older deploys
//     pre-oalles/eneriqx-backend#490);
//   - the backend emitted a value the SDK does not yet recognize
//     (forward-compat). Match against the named `Reason*` constants
//     and fall through to a default branch for the empty case.
type PlanLimitExceededError struct {
	*IqxLookupError
	Tier   string
	Limit  int
	Reason PlanLimitReason
}
