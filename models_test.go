package iqxlookup

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func intPtr(v int) *int { return &v }

// ---------------------------------------------------------------------------
// JSON round-trip tests (marshal → unmarshal → compare)
// ---------------------------------------------------------------------------

func TestModels_EmailValidationResult_RoundTrip(t *testing.T) {
	original := EmailValidationResult{
		Email:           "user@example.com",
		User:            "user",
		Domain:          "example.com",
		ValidFormat:     true,
		MxRecord:        true,
		ARecord:         true,
		RoleAddress:     false,
		DisposableEmail: true,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got EmailValidationResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got != original {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_PhoneValidationResult_RoundTrip(t *testing.T) {
	original := PhoneValidationResult{
		Number:              "+34612345678",
		Valid:               true,
		ValidE164:           true,
		E164Format:          "+34612345678",
		InternationalFormat: "+34 612 34 56 78",
		NationalFormat:      "612 34 56 78",
		CountryCode:         "ES",
		CountryName:         "Spain",
		EU:                  true,
		Carrier:             "Vodafone",
		PhoneType:           "mobile",
		Location:            "Spain",
		Timezones:           []string{"Europe/Madrid"},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got PhoneValidationResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Number != original.Number || got.Valid != original.Valid ||
		got.CountryCode != original.CountryCode || got.EU != original.EU ||
		len(got.Timezones) != len(original.Timezones) || got.Timezones[0] != original.Timezones[0] {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_IPGeolocation_RoundTrip(t *testing.T) {
	lat := 40.4168
	lng := -3.7038
	isEU := true
	original := IPGeolocation{
		IP:            "1.2.3.4",
		IPType:        "IPv4",
		CountryCode:   "ES",
		CountryName:   "Spain",
		RegionName:    "Community of Madrid",
		RegionCode:    "MD",
		CityName:      "Madrid",
		ContinentCode: "EU",
		ContinentName: "Europe",
		Lat:           &lat,
		Lng:           &lng,
		ZipCode:       "28013",
		Timezone:      "Europe/Madrid",
		IsEU:          &isEU,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got IPGeolocation
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.IP != original.IP || got.CountryCode != original.CountryCode || (got.IsEU == nil || *got.IsEU != *original.IsEU) {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
	if got.Lat == nil || *got.Lat != lat {
		t.Errorf("expected Lat=%v, got %v", lat, got.Lat)
	}
	if got.Lng == nil || *got.Lng != lng {
		t.Errorf("expected Lng=%v, got %v", lng, got.Lng)
	}
}

func TestModels_VatValidationResult_RoundTrip(t *testing.T) {
	original := VatValidationResult{
		CountryCode: "DE",
		VatNumber:   "DE123456789",
		Valid:       true,
		Name:        "Acme GmbH",
		Address:     "Unter den Linden 1, 10117 Berlin",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got VatValidationResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got != original {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_UserAgentResult_RoundTrip(t *testing.T) {
	original := UserAgentResult{
		UserAgentString: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120",
		BrowserFamily:   "Chrome",
		BrowserMajor:    "120",
		BrowserMinor:    "0",
		BrowserPatch:    "0",
		OSFamily:        "Windows",
		OSMajor:         "10",
		OSMinor:         "0",
		OSPatch:         "0",
		DeviceFamily:    "Other",
		DeviceBrand:     "",
		DeviceModel:     "",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got UserAgentResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got != original {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_IbanValidationResult_RoundTrip(t *testing.T) {
	original := IbanValidationResult{
		Iban:          "ES9121000418450200051332",
		Valid:         true,
		CountryCode:   "ES",
		BankCode:      "2100",
		BranchCode:    "0418",
		CheckDigit:    "91",
		AccountNumber: "0200051332",
		Bic:           "BSCHESMMXXX",
		BicValid:      true,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got IbanValidationResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got != original {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_BicValidationResult_RoundTrip(t *testing.T) {
	original := BicValidationResult{
		Bic:          "CAIXESBB",
		Valid:        true,
		BankCode:     "CAIX",
		CountryCode:  "ES",
		LocationCode: "BB",
		BranchCode:   "",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got BicValidationResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got != original {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_DnsLookupResult_RoundTrip(t *testing.T) {
	original := DnsLookupResult{
		Domain: "example.com",
		Records: []DnsRecord{
			{Type: "A", Name: "example.com", Value: "93.184.216.34", TTL: 3600, Priority: nil},
			{Type: "MX", Name: "example.com", Value: "mail.example.com", TTL: 1800, Priority: intPtr(10)},
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got DnsLookupResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Domain != original.Domain || len(got.Records) != len(original.Records) {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
	for i, rec := range original.Records {
		if !reflect.DeepEqual(got.Records[i], rec) {
			t.Errorf("record[%d] mismatch: got %+v, want %+v", i, got.Records[i], rec)
		}
	}
}

func TestModels_SslCertificateResult_RoundTrip(t *testing.T) {
	original := SslCertificateResult{
		Domain:          "example.com",
		Valid:           true,
		Issuer:          "Let's Encrypt",
		Subject:         "example.com",
		ValidFrom:       "2024-01-01T00:00:00Z",
		ValidTo:         "2024-04-01T00:00:00Z",
		DaysUntilExpiry: 90,
		Protocol:        "TLSv1.3",
		SerialNumber:    "ABC123",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got SslCertificateResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_PasswordStrengthResult_RoundTrip(t *testing.T) {
	original := PasswordStrengthResult{
		Score:            4,
		CrackTimeDisplay: "centuries",
		CrackTimeSeconds: 999999999.0,
		Guesses:          1e15,
		Warning:          "",
		Suggestions:      []string{"Use a mix of symbols", "Avoid common words"},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got PasswordStrengthResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Score != original.Score || got.CrackTimeDisplay != original.CrackTimeDisplay ||
		got.CrackTimeSeconds != original.CrackTimeSeconds || got.Guesses != original.Guesses ||
		len(got.Suggestions) != len(original.Suggestions) {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_CreditCardValidationResult_RoundTrip(t *testing.T) {
	original := CreditCardValidationResult{
		Valid:          true,
		LuhnValid:      true,
		CardBrand:      "VISA",
		LastFourDigits: "4242",
		CardType:       "credit",
		IssuingBank:    "Chase",
		CardCountry:    "US",
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got CreditCardValidationResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got != original {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

func TestModels_RateLimitInfo_RoundTrip(t *testing.T) {
	original := RateLimitInfo{
		Limit:     1000,
		Remaining: 750,
		Reset:     1700000000,
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got RateLimitInfo
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got != original {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", got, original)
	}
}

// ---------------------------------------------------------------------------
// Partial JSON → zero values for missing fields
// ---------------------------------------------------------------------------

func TestModels_PartialJSON_ZeroValuesForMissingFields(t *testing.T) {
	tests := []struct {
		name    string
		partial string
		check   func(t *testing.T)
	}{
		{
			name:    "EmailValidationResult missing boolean fields",
			partial: `{"email":"a@b.com"}`,
			check: func(t *testing.T) {
				var v EmailValidationResult
				if err := json.Unmarshal([]byte(`{"email":"a@b.com"}`), &v); err != nil {
					t.Fatalf("unmarshal failed: %v", err)
				}
				if v.Email != "a@b.com" {
					t.Errorf("expected email=a@b.com, got %q", v.Email)
				}
				if v.ValidFormat || v.MxRecord || v.ARecord || v.RoleAddress || v.DisposableEmail {
					t.Error("expected all bool fields to be false when absent from JSON")
				}
				if v.User != "" || v.Domain != "" {
					t.Error("expected string fields to be empty when absent from JSON")
				}
			},
		},
		{
			name: "VatValidationResult missing valid field",
			check: func(t *testing.T) {
				var v VatValidationResult
				if err := json.Unmarshal([]byte(`{"countryCode":"DE","vatNumber":"123"}`), &v); err != nil {
					t.Fatalf("unmarshal failed: %v", err)
				}
				if v.Valid {
					t.Error("expected Valid=false when absent from JSON")
				}
				if v.Name != "" || v.Address != "" {
					t.Error("expected empty string fields when absent")
				}
			},
		},
		{
			name: "DnsLookupResult missing records",
			check: func(t *testing.T) {
				var v DnsLookupResult
				if err := json.Unmarshal([]byte(`{"domain":"example.com"}`), &v); err != nil {
					t.Fatalf("unmarshal failed: %v", err)
				}
				if v.Domain != "example.com" {
					t.Errorf("expected domain=example.com, got %q", v.Domain)
				}
				if v.Records != nil {
					t.Errorf("expected nil Records when absent, got %v", v.Records)
				}
			},
		},
		{
			name: "IPGeolocation missing lat/lng pointers",
			check: func(t *testing.T) {
				var v IPGeolocation
				if err := json.Unmarshal([]byte(`{"ip":"1.2.3.4"}`), &v); err != nil {
					t.Fatalf("unmarshal failed: %v", err)
				}
				if v.Lat != nil {
					t.Errorf("expected nil Lat when absent, got %v", v.Lat)
				}
				if v.Lng != nil {
					t.Errorf("expected nil Lng when absent, got %v", v.Lng)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

// ---------------------------------------------------------------------------
// Extra unknown JSON fields silently ignored
// ---------------------------------------------------------------------------

func TestModels_ExtraFieldsIgnored(t *testing.T) {
	tests := []struct {
		name  string
		input string
		check func(t *testing.T, data []byte)
	}{
		{
			name:  "EmailValidationResult extra fields",
			input: `{"email":"a@b.com","unknownField":"ignored","anotherExtra":42}`,
			check: func(t *testing.T, data []byte) {
				var v EmailValidationResult
				if err := json.Unmarshal(data, &v); err != nil {
					t.Fatalf("unmarshal failed with extra fields: %v", err)
				}
				if v.Email != "a@b.com" {
					t.Errorf("expected email=a@b.com, got %q", v.Email)
				}
			},
		},
		{
			name:  "PhoneValidationResult extra fields",
			input: `{"number":"+1234567890","valid":true,"extraKey":"value"}`,
			check: func(t *testing.T, data []byte) {
				var v PhoneValidationResult
				if err := json.Unmarshal(data, &v); err != nil {
					t.Fatalf("unmarshal failed with extra fields: %v", err)
				}
				if !v.Valid {
					t.Error("expected Valid=true")
				}
			},
		},
		{
			name:  "RateLimitInfo extra fields",
			input: `{"limit":100,"remaining":50,"reset":9999,"futureField":true}`,
			check: func(t *testing.T, data []byte) {
				var v RateLimitInfo
				if err := json.Unmarshal(data, &v); err != nil {
					t.Fatalf("unmarshal failed with extra fields: %v", err)
				}
				if v.Limit != 100 || v.Remaining != 50 {
					t.Errorf("unexpected values: %+v", v)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, []byte(tt.input))
		})
	}
}

// ---------------------------------------------------------------------------
// JSON tag correctness — verify camelCase keys in marshalled output
// ---------------------------------------------------------------------------

func TestModels_JSONTagsCamelCase(t *testing.T) {
	tests := []struct {
		name     string
		value    interface{}
		wantKeys []string
	}{
		{
			name: "EmailValidationResult",
			value: EmailValidationResult{
				Email: "a@b.com", ValidFormat: true, MxRecord: true,
				ARecord: true, RoleAddress: false, DisposableEmail: false,
			},
			wantKeys: []string{"email", "user", "domain", "validFormat", "mxRecord", "aRecord", "roleAddress", "disposableEmail"},
		},
		{
			name:     "VatValidationResult",
			value:    VatValidationResult{CountryCode: "DE", VatNumber: "123", Valid: true, Name: "Acme", Address: "Street 1"},
			wantKeys: []string{"countryCode", "vatNumber", "valid", "name", "address"},
		},
		{
			name:     "IbanValidationResult",
			value:    IbanValidationResult{Iban: "DE89370400440532013000", Valid: true, CountryCode: "DE", BankCode: "3704", BranchCode: "0044", CheckDigit: "89", AccountNumber: "0532013000", Bic: "BIC", BicValid: true},
			wantKeys: []string{"iban", "valid", "countryCode", "bankCode", "branchCode", "checkDigit", "accountNumber", "bic", "bicValid"},
		},
		{
			name:     "BicValidationResult",
			value:    BicValidationResult{Bic: "DEUTDEDB", Valid: true, BankCode: "DEUT", CountryCode: "DE", LocationCode: "DB", BranchCode: ""},
			wantKeys: []string{"bic", "valid", "bankCode", "countryCode", "locationCode", "branchCode"},
		},
		{
			name:     "DnsRecord",
			value:    DnsRecord{Type: "A", Name: "example.com", Value: "1.2.3.4", TTL: 300, Priority: intPtr(0)},
			wantKeys: []string{"type", "name", "value", "ttl", "priority"},
		},
		{
			name:     "SslCertificateResult",
			value:    SslCertificateResult{Domain: "example.com", Valid: true, DaysUntilExpiry: 90},
			wantKeys: []string{"domain", "valid", "issuer", "subject", "validFrom", "validTo", "daysUntilExpiry", "protocol", "serialNumber"},
		},
		{
			name:     "CreditCardValidationResult",
			value:    CreditCardValidationResult{Valid: true, CardBrand: "VISA", LuhnValid: true, CardType: "credit", IssuingBank: "Chase", CardCountry: "US"},
			wantKeys: []string{"valid", "cardBrand", "lastFourDigits", "cardType", "issuingBank", "cardCountry", "luhnValid"},
		},
		{
			name:     "RateLimitInfo",
			value:    RateLimitInfo{Limit: 100, Remaining: 50, Reset: 9999},
			wantKeys: []string{"limit", "remaining", "reset"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatalf("marshal failed: %v", err)
			}
			jsonStr := string(data)
			for _, key := range tt.wantKeys {
				quoted := `"` + key + `"`
				if !strings.Contains(jsonStr, quoted) {
					t.Errorf("expected key %q in JSON output, got: %s", key, jsonStr)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Nil/empty slices: PhoneValidationResult.Timezones, DnsLookupResult.Records,
// PasswordStrengthResult.Suggestions
// ---------------------------------------------------------------------------

func TestModels_NilSlices_MarshalAsNull(t *testing.T) {
	// nil slices marshal as JSON null (Go default behaviour)
	phone := PhoneValidationResult{Number: "+1"}
	data, err := json.Marshal(phone)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if !strings.Contains(string(data), `"timezones":null`) {
		t.Errorf("expected nil Timezones to marshal as null, got: %s", data)
	}
}

func TestModels_EmptySlices_MarshalAsEmptyArray(t *testing.T) {
	// Explicitly set slices to empty (non-nil) — should marshal as []
	dns := DnsLookupResult{Domain: "example.com", Records: []DnsRecord{}}
	data, err := json.Marshal(dns)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if !strings.Contains(string(data), `"records":[]`) {
		t.Errorf("expected empty Records to marshal as [], got: %s", data)
	}
}

func TestModels_PasswordStrengthResult_NilSuggestions(t *testing.T) {
	psr := PasswordStrengthResult{Score: 1, CrackTimeDisplay: "instant"}
	data, err := json.Marshal(psr)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if !strings.Contains(string(data), `"suggestions":null`) {
		t.Errorf("expected nil Suggestions to marshal as null, got: %s", data)
	}
}

func TestModels_PasswordStrengthResult_MultipleSuggestions_RoundTrip(t *testing.T) {
	original := PasswordStrengthResult{
		Score:            2,
		CrackTimeDisplay: "10 minutes",
		CrackTimeSeconds: 600.0,
		Guesses:          1e6,
		Warning:          "This is a common password",
		Suggestions:      []string{"add symbols", "increase length", "avoid dictionary words"},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got PasswordStrengthResult
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if len(got.Suggestions) != 3 {
		t.Errorf("expected 3 suggestions, got %d", len(got.Suggestions))
	}
	for i, s := range original.Suggestions {
		if got.Suggestions[i] != s {
			t.Errorf("suggestion[%d]: got %q, want %q", i, got.Suggestions[i], s)
		}
	}
}

// ---------------------------------------------------------------------------
// Zero-value structs are usable (marshal a default struct, verify no panic)
// ---------------------------------------------------------------------------

func TestModels_ZeroValueStructs_MarshalNoPanic(t *testing.T) {
	structs := []interface{}{
		EmailValidationResult{},
		PhoneValidationResult{},
		IPGeolocation{},
		VatValidationResult{},
		UserAgentResult{},
		IbanValidationResult{},
		BicValidationResult{},
		DnsRecord{},
		DnsLookupResult{},
		SslCertificateResult{},
		PasswordStrengthResult{},
		CreditCardValidationResult{},
		RateLimitInfo{},
	}

	for _, s := range structs {
		data, err := json.Marshal(s)
		if err != nil {
			t.Errorf("marshal of zero-value %T failed: %v", s, err)
		}
		if len(data) == 0 {
			t.Errorf("marshal of zero-value %T produced empty output", s)
		}
	}
}

// ---------------------------------------------------------------------------
// IPGeolocation with nil Lat/Lng pointer fields
// ---------------------------------------------------------------------------

func TestModels_IPGeolocation_NilLatLng(t *testing.T) {
	geo := IPGeolocation{
		IP:          "1.2.3.4",
		CountryCode: "US",
		Lat:         nil,
		Lng:         nil,
	}

	data, err := json.Marshal(geo)
	if err != nil {
		t.Fatalf("marshal of IPGeolocation with nil Lat/Lng failed: %v", err)
	}

	if !strings.Contains(string(data), `"lat":null`) {
		t.Errorf("expected lat:null in output, got: %s", data)
	}
	if !strings.Contains(string(data), `"lng":null`) {
		t.Errorf("expected lng:null in output, got: %s", data)
	}

	// Unmarshal back — pointers must remain nil
	var got IPGeolocation
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Lat != nil {
		t.Errorf("expected nil Lat after unmarshal of null, got %v", *got.Lat)
	}
	if got.Lng != nil {
		t.Errorf("expected nil Lng after unmarshal of null, got %v", *got.Lng)
	}
}

func TestModels_IPGeolocation_NonNilLatLng(t *testing.T) {
	lat := 51.5074
	lng := -0.1278
	geo := IPGeolocation{
		IP:  "8.8.8.8",
		Lat: &lat,
		Lng: &lng,
	}

	data, err := json.Marshal(geo)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var got IPGeolocation
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if got.Lat == nil || *got.Lat != lat {
		t.Errorf("expected Lat=%v, got %v", lat, got.Lat)
	}
	if got.Lng == nil || *got.Lng != lng {
		t.Errorf("expected Lng=%v, got %v", lng, got.Lng)
	}
}

func TestModels_IPGeolocation_ExplicitNullLatLng(t *testing.T) {
	// When JSON explicitly contains null for lat/lng, pointers stay nil
	input := `{"ip":"10.0.0.1","ipType":"IPv4","countryCode":"US","isEU":false,"lat":null,"lng":null}`
	var got IPGeolocation
	if err := json.Unmarshal([]byte(input), &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Lat != nil {
		t.Errorf("expected nil Lat for JSON null, got %v", *got.Lat)
	}
	if got.Lng != nil {
		t.Errorf("expected nil Lng for JSON null, got %v", *got.Lng)
	}
}
