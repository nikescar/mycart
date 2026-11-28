package models

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// OAuthProvider is one OAuth2 PKCE provider config (github or google).
type OAuthProvider struct {
	Core
	Provider     string `json:"provider"`
	Enabled      bool   `json:"enabled"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"-"` // Never marshaled
}

// OAuthSettings holds admin-editable OAuth provider configs.
// Sent to and from the admin settings API.
type OAuthSettings struct {
	GitHub OAuthProviderConfig `json:"github"`
	Google OAuthProviderConfig `json:"google"`
}

// OAuthProviderConfig is one provider's config in the admin UI.
type OAuthProviderConfig struct {
	Enabled      bool   `json:"enabled"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret,omitempty"`
}

// Validate is ...
func (v OAuthSettings) Validate() error {
	return validation.ValidateStruct(&v,
		validation.Field(&v.GitHub, validation.By(validateOAuthProviderConfig)),
		validation.Field(&v.Google, validation.By(validateOAuthProviderConfig)),
	)
}

func validateOAuthProviderConfig(value any) error {
	cfg, ok := value.(OAuthProviderConfig)
	if !ok {
		return nil
	}
	if cfg.Enabled && cfg.ClientID == "" {
		return validation.NewError("oauth_client_id_required", "client_id required when enabled")
	}
	return nil
}

// CustomerOAuth links a customer account to an OAuth provider identity.
type CustomerOAuth struct {
	Core
	CustomerID  string `json:"customer_id"`
	Provider    string `json:"provider"`
	ProviderUID string `json:"provider_uid"`
	Email       string `json:"email"`
}
