package services

import (
	"XemTheThao/constants"
	"XemTheThao/models/classes"
	"XemTheThao/models/interfaces"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sync"
)

func init() {
	// Inject GetServerDomain into services package for dynamic domain resolution
	SetServerDomainFunc(GetServerDomain)
}

// requestBaseURL stores the current request's base URL (thread-local simulation using goroutine ID)
// This is a simple approach - for production, consider using context.Context
var (
	requestBaseURLMu sync.RWMutex
	requestBaseURL   string
)

// SetRequestBaseURL sets the base URL for the current request
// Should be called at the beginning of each HTTP handler
func SetRequestBaseURL(baseURL string) {
	requestBaseURLMu.Lock()
	defer requestBaseURLMu.Unlock()
	requestBaseURL = baseURL
}

// ClearRequestBaseURL clears the request base URL
// Should be called at the end of each HTTP handler (defer)
func ClearRequestBaseURL() {
	requestBaseURLMu.Lock()
	defer requestBaseURLMu.Unlock()
	requestBaseURL = ""
}

// getRequestBaseURL returns the current request's base URL if set
func getRequestBaseURL() string {
	requestBaseURLMu.RLock()
	defer requestBaseURLMu.RUnlock()
	return requestBaseURL
}

// Helper functions for pointer types
func StringPtr(s string) *string {
	return &s
}

func BoolPtr(b bool) *bool {
	return &b
}

func IntPtr(i int) *int {
	return &i
}

// Helper functions for pointer conversion
func PtrImageDisplay(d interfaces.ImageDisplay) *interfaces.ImageDisplay { return &d }
func PtrImageShape(s interfaces.ImageShape) *interfaces.ImageShape       { return &s }

// CreateStandardNotice creates a standard notice with common parameters
// Used across different providers for consistent notice implementation
// Uses GetServerDomain() which automatically checks for request-scoped base URL
func CreateStandardNotice() *interfaces.INotice {
	serverDomain := GetServerDomain()

	return &interfaces.INotice{
		ID:        "notice",
		Link:      StringPtr("https://t.me/xemgicungshare"),
		Icon:      StringPtr(fmt.Sprintf("%s/assets/telegram_sp.png", serverDomain)),
		Closeable: BoolPtr(true),
	}
}

// GetBaseURLFromRequest extracts the base URL from an HTTP request
// It uses the Host header and determines the scheme (http/https)
func GetBaseURLFromRequest(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	// Check X-Forwarded-Proto header for proxy scenarios
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	host := r.Host
	if host == "" {
		// Fallback to SERVER_DOMAIN if Host is empty
		return GetServerDomain()
	}
	return fmt.Sprintf("%s://%s", scheme, host)
}

// GetServerDomain returns the server domain
// It first checks for a request-scoped base URL (set via SetRequestBaseURL)
// If not set, falls back to SERVER_DOMAIN environment variable
func GetServerDomain() string {
	// First check if there's a request-scoped base URL
	if reqBaseURL := getRequestBaseURL(); reqBaseURL != "" {
		return reqBaseURL
	}
	// Fall back to environment variable
	serverDomain := os.Getenv("SERVER_DOMAIN")
	if serverDomain == "" {
		serverDomain = "http://localhost"
	}
	return serverDomain
}

// GetProviderURL constructs provider URL from server domain and provider param
// Uses GetServerDomain() which automatically checks for request-scoped base URL
func GetProviderURL(paramEnvKey string, defaultParam string) string {
	serverDomain := GetServerDomain()
	param := os.Getenv(paramEnvKey)
	if param == "" {
		param = defaultParam
	}
	return serverDomain + param
}

// ResolveImageURL converts relative image URLs to full URLs
// If the URL starts with "/", it prepends the server domain
// Uses GetServerDomain() which automatically checks for request-scoped base URL
func ResolveImageURL(imageURL string) string {
	if imageURL == "" {
		return imageURL
	}
	// If URL starts with "/", prepend server domain
	if len(imageURL) > 0 && imageURL[0] == '/' {
		return GetServerDomain() + imageURL
	}
	// Otherwise return as-is (already full URL)
	return imageURL
}

func GetMonPlayerProviderDeepLink(providerParam string, defaultParam string) string {
	return fmt.Sprintf(constants.MONPLAYER_PROVIDER_DEEP_LINK, url.QueryEscape(GetProviderURL(providerParam, defaultParam)))
}

func GenerateGroup(providerParam string, defaultParam string, providerId string, providerName string, providerImage string, providerDesc string) classes.Group {
	providerURL := GetProviderURL(providerParam, defaultParam)
	providerImageURL := ResolveImageURL(providerImage)

	providerGroup := classes.Group{
		ID:   providerId,
		Name: providerName,
		Image: &interfaces.IImage{
			URL:     providerImageURL,
			Display: PtrImageDisplay(interfaces.ImageDisplayCover),
			Shape:   PtrImageShape(interfaces.ImageShapeSquare),
			Width:   IntPtr(100),
			Height:  IntPtr(100),
		},
		Display: classes.GroupDisplayTextBelow,
		RemoteData: &interfaces.IRemoteData{
			URL:      fmt.Sprintf(constants.MONPLAYER_PROVIDER_DEEP_LINK, url.QueryEscape(providerURL)),
			External: BoolPtr(true),
		},
	}

	return providerGroup
}

// providerDef holds the static configuration for a single provider.
type providerDef struct {
	id           string
	paramEnvKey  string
	defaultParam string
	name         string
	imageURL     string
}

// allProviders is the single source of truth for all known providers.
// To add a new provider, just append one entry here — nothing else needs to change.
var allProviders = []providerDef{
	{constants.STREAMED_ID, constants.STREAMED_PARAM, "/streamed", constants.STREAMED_NAME, constants.STREAMED_IMAGE_URL},
	{constants.BUNCHA_ID, constants.BUNCHA_PARAM, "/buncha", constants.BUNCHA_NAME, constants.BUNCHA_IMAGE_URL},
	{constants.LUONGSON_ID, constants.LUONGSON_PARAM, "/luongson", constants.LUONGSON_NAME, constants.LUONGSON_IMAGE_URL},
	{constants.KHANDAI_ID, constants.KHANDAI_PARAM, "/khandaia", constants.KHANDAI_NAME, constants.KHANDAI_IMAGE_URL},
	{constants.GAVANG_ID, constants.GAVANG_PARAM, "/gavang", constants.GAVANG_NAME, constants.GAVANG_IMAGE_URL},
	{constants.HOIQUAN_ID, constants.HOIQUAN_PARAM, "/hoiquan", constants.HOIQUAN_NAME, constants.HOIQUAN_IMAGE_URL},
	{constants.SOCOLIVE_ID, constants.SOCOLIVE_PARAM, "/socolive", constants.SOCOLIVE_NAME, constants.SOCOLIVE_IMAGE_URL},
	{constants.HOADAO_ID, constants.HOADAO_PARAM, "/hoadao", constants.HOADAO_NAME, constants.HOADAO_IMAGE_URL},
	{constants.THIENDINH_ID, constants.THIENDINH_PARAM, "/thiendinh", constants.THIENDINH_NAME, constants.THIENDINH_IMAGE_URL},
	{constants.QUECHOA_ID, constants.QUECHOA_PARAM, "/quechoa", constants.QUECHOA_NAME, constants.QUECHOA_IMAGE_URL},
	{constants.XAYCON_ID, constants.XAYCON_PARAM, "/xaycon", constants.XAYCON_NAME, constants.XAYCON_IMAGE_URL},
}

// CreateGroupForRelatedProviders creates a group with related providers.
// providerId is the ID of the current provider, which will be excluded from the list.
func CreateGroupForRelatedProviders(providerId string) *classes.Group {
	relatedGroup := &classes.Group{
		ID:         "related",
		Name:       "Có thể bạn quan tâm.",
		Display:    classes.GroupDisplayHorizontal,
		GridNumber: IntPtr(1),
	}

	currentRelatedId := mapProviderIdToRelatedId(providerId)

	var groups []classes.Group
	for _, p := range allProviders {
		if currentRelatedId == p.id {
			continue // skip the current provider
		}
		groups = append(groups, GenerateGroup(p.paramEnvKey, p.defaultParam, p.id, p.name, p.imageURL, ""))
	}

	relatedGroup.Groups = groups
	return relatedGroup
}

// mapProviderIdToRelatedId returns the related-group ID for a given provider ID,
// or an empty string if the provider is not in the known list.
func mapProviderIdToRelatedId(providerId string) string {
	for _, p := range allProviders {
		if p.id == providerId {
			return p.id
		}
	}
	return ""
}
