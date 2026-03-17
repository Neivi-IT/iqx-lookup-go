package iqxlookup

// EmailValidationResult holds the result of an email validation request.
type EmailValidationResult struct {
	Email             string `json:"email"`
	User              string `json:"user"`
	Domain            string `json:"domain"`
	ValidFormat       bool   `json:"validFormat"`
	MxRecord          bool   `json:"mxRecord"`
	ARecord           bool   `json:"aRecord"`
	RoleAddress       bool   `json:"roleAddress"`
	DisposableEmail   bool   `json:"disposableEmail"`
	FreeEmailProvider bool   `json:"freeEmailProvider"`
}

// PhoneValidationResult holds the result of a phone number validation request.
type PhoneValidationResult struct {
	Number              string   `json:"number"`
	Valid               bool     `json:"valid"`
	ValidE164           bool     `json:"validE164"`
	E164Format          string   `json:"e164Format"`
	InternationalFormat string   `json:"internationalFormat"`
	NationalFormat      string   `json:"nationalFormat"`
	CountryCode         string   `json:"countryCode"`
	CountryName         string   `json:"countryName"`
	EU                  bool     `json:"eu"`
	Carrier             string   `json:"carrier"`
	PhoneType           string   `json:"phoneType"`
	Location            string   `json:"location"`
	Timezones           []string `json:"timezones"`
}

// IPGeolocation holds the result of an IP geolocation request.
type IPGeolocation struct {
	IP              string   `json:"ip"`
	IPType          string   `json:"ipType"`
	CountryCode     string   `json:"countryCode"`
	CountryName     string   `json:"countryName"`
	RegionName      string   `json:"regionName"`
	RegionCode      string   `json:"regionCode"`
	CityName        string   `json:"cityName"`
	ContinentCode   string   `json:"continentCode"`
	ContinentName   string   `json:"continentName"`
	Lat             *float64 `json:"lat"`
	Lng             *float64 `json:"lng"`
	ZipCode         string   `json:"zipCode"`
	Timezone        string   `json:"timezone"`
	IsEU            *bool    `json:"isEU"`
	ASN             *int64   `json:"asn"`
	ASNOrganization string   `json:"asnOrganization"`
}

// VatValidationResult holds the result of a VAT number validation request.
type VatValidationResult struct {
	CountryCode string `json:"countryCode"`
	VatNumber   string `json:"vatNumber"`
	Valid       bool   `json:"valid"`
	Name        string `json:"name"`
	Address     string `json:"address"`
}

// UserAgentResult holds the result of a user-agent parsing request.
type UserAgentResult struct {
	UserAgentString string `json:"userAgentString"`
	BrowserFamily   string `json:"browserFamily"`
	BrowserMajor    string `json:"browserMajor"`
	BrowserMinor    string `json:"browserMinor"`
	BrowserPatch    string `json:"browserPatch"`
	OSFamily        string `json:"osFamily"`
	OSMajor         string `json:"osMajor"`
	OSMinor         string `json:"osMinor"`
	OSPatch         string `json:"osPatch"`
	DeviceFamily    string `json:"deviceFamily"`
	DeviceBrand     string `json:"deviceBrand"`
	DeviceModel     string `json:"deviceModel"`
}

// IbanValidationResult holds the result of an IBAN validation request.
type IbanValidationResult struct {
	Iban          string `json:"iban"`
	Valid         bool   `json:"valid"`
	CountryCode   string `json:"countryCode"`
	BankCode      string `json:"bankCode"`
	BranchCode    string `json:"branchCode"`
	CheckDigit    string `json:"checkDigit"`
	AccountNumber string `json:"accountNumber"`
	Bic           string `json:"bic"`
	BicValid      bool   `json:"bicValid"`
}

// BicValidationResult holds the result of a BIC validation request.
type BicValidationResult struct {
	Bic          string `json:"bic"`
	Valid        bool   `json:"valid"`
	BankCode     string `json:"bankCode"`
	CountryCode  string `json:"countryCode"`
	LocationCode string `json:"locationCode"`
	BranchCode   string `json:"branchCode"`
}

// DnsRecord represents a single DNS record.
type DnsRecord struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	TTL      int64  `json:"ttl"`
	Priority *int   `json:"priority"`
}

// SpfResult holds SPF record analysis information.
type SpfResult struct {
	Present    bool     `json:"present"`
	RawRecord  string   `json:"rawRecord"`
	Qualifier  string   `json:"qualifier"`
	Mechanisms []string `json:"mechanisms"`
}

// DmarcResult holds DMARC record analysis information.
type DmarcResult struct {
	Present         bool   `json:"present"`
	RawRecord       string `json:"rawRecord"`
	Policy          string `json:"policy"`
	SubdomainPolicy string `json:"subdomainPolicy"`
	ReportingEmail  string `json:"reportingEmail"`
}

// DnsSecuritySummary holds DNS security information including SPF, DKIM and DMARC.
type DnsSecuritySummary struct {
	Spf       SpfResult   `json:"spf"`
	DkimFound bool        `json:"dkimFound"`
	Dmarc     DmarcResult `json:"dmarc"`
}

// DnsLookupResult holds the result of a DNS lookup request.
type DnsLookupResult struct {
	Domain      string              `json:"domain"`
	Records     []DnsRecord         `json:"records"`
	QueryTimeMs int64               `json:"queryTimeMs"`
	Security    *DnsSecuritySummary `json:"security"`
}

// SslCertificateResult holds the result of an SSL certificate check.
type SslCertificateResult struct {
	Domain                  string   `json:"domain"`
	Valid                   bool     `json:"valid"`
	Issuer                  string   `json:"issuer"`
	Subject                 string   `json:"subject"`
	ValidFrom               string   `json:"validFrom"`
	ValidTo                 string   `json:"validTo"`
	DaysUntilExpiry         int64    `json:"daysUntilExpiry"`
	Protocol                string   `json:"protocol"`
	SerialNumber            string   `json:"serialNumber"`
	Grade                   string   `json:"grade"`
	Warnings                []string `json:"warnings"`
	SignatureAlgorithm      string   `json:"signatureAlgorithm"`
	SubjectAlternativeNames []string `json:"subjectAlternativeNames"`
	CipherSuite             string   `json:"cipherSuite"`
	ChainLength             int      `json:"chainLength"`
	ErrorMessage            string   `json:"errorMessage"`
}

// PasswordStrengthResult holds the result of a password strength analysis.
type PasswordStrengthResult struct {
	Score            int      `json:"score"`
	CrackTimeDisplay string   `json:"crackTimeDisplay"`
	CrackTimeSeconds float64  `json:"crackTimeSeconds"`
	Guesses          float64  `json:"guesses"`
	Warning          string   `json:"warning"`
	Suggestions      []string `json:"suggestions"`
	Breached         bool     `json:"breached"`
	BreachCount      int      `json:"breachCount"`
}

// CreditCardValidationResult holds the result of a credit card validation.
type CreditCardValidationResult struct {
	Valid          bool   `json:"valid"`
	LuhnValid      bool   `json:"luhnValid"`
	CardBrand      string `json:"cardBrand"`
	LastFourDigits string `json:"lastFourDigits"`
	CardType       string `json:"cardType"`
	IssuingBank    string `json:"issuingBank"`
	CardCountry    string `json:"cardCountry"`
	CardCategory   string `json:"cardCategory"`
}

// RateLimitInfo contains rate limit information extracted from response headers.
type RateLimitInfo struct {
	Limit     int   `json:"limit"`
	Remaining int   `json:"remaining"`
	Reset     int64 `json:"reset"`
}
