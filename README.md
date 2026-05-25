# iqx-lookup-go

Go client for the [IQX Lookup](https://iqxlookup.neivi.es) validation and geolocation API. Zero external dependencies.

## Installation

```bash
go get github.com/Neivi-IT/iqx-lookup-go
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	iqx "github.com/Neivi-IT/iqx-lookup-go"
)

func main() {
	client := iqx.New("your-api-key")
	ctx := context.Background()

	// --- Example 1: Validate an email address ---
	email, err := client.ValidateEmail(ctx, "user@example.com")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Valid format: %v, MX: %v, Disposable: %v\n",
		email.ValidFormat, email.MxRecord, email.DisposableEmail)

	// --- Example 2: Geolocate an IP address ---
	geo, err := client.GeolocateIP(ctx, "8.8.8.8")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Country: %s, City: %s\n", geo.CountryName, geo.CityName)

	// --- Example 3: Check an SSL certificate ---
	ssl, err := client.CheckSsl(ctx, "example.com")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Valid: %v, Grade: %s, Days until expiry: %d\n",
		ssl.Valid, ssl.Grade, ssl.DaysUntilExpiry)
}
```

## API Reference

All methods accept a `context.Context` as the first parameter and return a typed result pointer plus an `error`.

| Method | Signature | Description |
|--------|-----------|-------------|
| `ValidateEmail` | `(ctx, address string)` | Validate email format, MX/A records, disposable and role-based detection |
| `ValidatePhone` | `(ctx, number, countryCode string)` | Validate and parse a phone number (pass `""` for countryCode to omit) |
| `GeolocateIP` | `(ctx, ip string)` | Geolocate an IP address (pass `""` to geolocate the caller) |
| `ValidateVat` | `(ctx, countryCode, number string)` | Validate a European VAT number via the VIES service |
| `ParseUserAgent` | `(ctx, ua string)` | Parse a user-agent string into browser, OS, and device components |
| `ValidateIban` | `(ctx, iban string)` | Validate an IBAN and return bank name and BIC |
| `ValidateBic` | `(ctx, bic string)` | Validate a BIC/SWIFT code and return bank details |
| `LookupDns` | `(ctx, domain, types string)` | Look up DNS records (pass `""` for types to query all) |
| `CheckSsl` | `(ctx, domain string)` | Check SSL/TLS certificate validity, grade, and expiry |
| `AnalyzePassword` | `(ctx, password string)` | Analyze password strength, crack time, and breach status |
| `ValidateCreditCard` | `(ctx, cardNumber string)` | Validate a credit card number (Luhn algorithm, card type, issuer) |
| `LastRateLimitInfo` | `()` | Returns `*RateLimitInfo` from the most recent API response (nil if none) |

## Configuration

```go
client := iqx.New("your-api-key")
```

The API key is the only required parameter. For advanced use cases, functional options are available:

| Option | Default | Description |
|--------|---------|-------------|
| `WithBaseURL(url)` | `https://api.iqxlookup.neivi.es` | Override the API base URL |
| `WithTimeout(d)` | `10s` | HTTP client timeout |

The base URL is resolved with priority: **`WithBaseURL()` option > `LOOKUP_BASE_URL` env var > default**. Useful for local development:

```bash
export LOOKUP_BASE_URL=http://localhost:8081
```

## Error Handling

All API errors are returned as typed values. Use `errors.As` to inspect specific error types:

```go
import "errors"

result, err := client.ValidateEmail(ctx, "test@example.com")
if err != nil {
	var rateLimitErr *iqx.RateLimitError
	if errors.As(err, &rateLimitErr) {
		fmt.Printf("Rate limited. Retry after %d seconds\n", rateLimitErr.RetryAfter)
		return
	}

	var unauthorizedErr *iqx.UnauthorizedError
	if errors.As(err, &unauthorizedErr) {
		fmt.Println("Invalid API key")
		return
	}

	// Generic API error fallback
	var apiErr *iqx.IqxLookupError
	if errors.As(err, &apiErr) {
		fmt.Printf("API error %d: %s\n", apiErr.StatusCode, apiErr.Message)
		return
	}

	log.Fatal(err) // network or other error
}
```

Available error types: `UnauthorizedError` (401), `PlanLimitExceededError` (402), `ForbiddenError` (403), `NotFoundError` (404), `RateLimitError` (429), `ServiceUnavailableError` (503). All embed `*IqxLookupError`.

### Plan limit errors (HTTP 402)

The plan-limit gate distinguishes *why* a request was rejected via the optional `Reason` field on `PlanLimitExceededError`. Branch on the reason to surface accurate UX — for example `ReasonTenantResolutionFailed` means the caller is misconfigured (no resolvable tenant context), not that they actually exceeded a quota:

```go
import (
	"errors"
	"fmt"
	iqx "github.com/Neivi-IT/iqx-lookup-go"
)

result, err := client.ValidateEmail(ctx, "user@example.com")
if err != nil {
	var ple *iqx.PlanLimitExceededError
	if errors.As(err, &ple) {
		switch ple.Reason {
		case iqx.ReasonTenantResolutionFailed:
			fmt.Println("No valid tenant context — check your auth setup.")
		case iqx.ReasonLimitResolutionFailed:
			fmt.Println("Transient backend error — retry shortly.")
		default:
			// ReasonQuotaExceeded OR empty (legacy backend, or forward-compat unknown)
			fmt.Printf("Plan quota exceeded (%s, limit=%d). Consider upgrading.\n", ple.Tier, ple.Limit)
		}
	}
}
```

| `Reason` value | Meaning | Recommended UX |
|---|---|---|
| `ReasonQuotaExceeded` | Caller has genuinely exceeded their plan quota | "Upgrade your plan" CTA |
| `ReasonTenantResolutionFailed` | Request reached the gate with no resolvable tenant context | "Check your auth setup" |
| `ReasonLimitResolutionFailed` | Backend SPI failure resolving the limit (likely transient) | "Retry shortly" / escalate |
| `""` (empty) | Older backend deploy not yet emitting `reason`, OR a future backend value the SDK does not yet recognize | Fall back to the legacy "upgrade your plan" branch |

**Backward compat:** consumers reading only `Tier` + `Limit` from `PlanLimitExceededError` continue to work unchanged.

**Forward compat:** when the backend introduces a 4th value, this SDK surfaces it as `Reason: ""` until the SDK is updated. The `default` branch in your `switch` handles both the legacy and the forward-compat cases.

## Requirements

- Go 1.21+
- Zero external dependencies (stdlib only)

## License

[Apache-2.0](LICENSE)
