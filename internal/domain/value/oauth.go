package value

// OAuthProvider represents an OAuth provider
type OAuthProvider string

const (
	OAuthProviderGoogle  OAuthProvider = "google"
	OAuthProviderDiscord OAuthProvider = "discord"
)

// ParseOAuthProvider parses a string into OAuthProvider
func ParseOAuthProvider(s string) (OAuthProvider, error) {
	switch s {
	case "google":
		return OAuthProviderGoogle, nil
	case "discord":
		return OAuthProviderDiscord, nil
	default:
		return "", ErrInvalidOAuthProvider
	}
}

// IsValid checks if OAuthProvider is valid
func (p OAuthProvider) IsValid() bool {
	switch p {
	case OAuthProviderGoogle, OAuthProviderDiscord:
		return true
	}
	return false
}

// String returns string representation of OAuthProvider
func (p OAuthProvider) String() string {
	return string(p)
}
