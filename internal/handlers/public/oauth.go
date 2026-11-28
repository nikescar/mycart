package handlers

import (
	"github.com/gofiber/fiber/v3"
	"golang.org/x/oauth2"

	"github.com/shurco/mycart/internal/oauth"
	"github.com/shurco/mycart/internal/queries"
	"github.com/shurco/mycart/pkg/errors"
	"github.com/shurco/mycart/pkg/logging"
	"github.com/shurco/mycart/pkg/webutil"
)

// OAuthInitiate starts OAuth2 PKCE flow for the given provider.
//
// @Summary      Start OAuth login
// @Description  Initiate OAuth2 PKCE flow for GitHub or Google
// @Tags         Account
// @Param        provider path string true "Provider name (github or google)"
// @Success      307 "Redirect to provider"
// @Failure      404 {object} webutil.HTTPResponse "Provider disabled or cabinet off"
// @Failure      500 {object} webutil.HTTPResponse "Internal error"
// @Router       /api/customer/oauth/{provider} [get]
func OAuthInitiate(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	providerName := c.Params("provider")
	if providerName != "github" && providerName != "google" {
		return webutil.StatusNotFound(c)
	}

	// Load provider config
	provider, err := db.OAuthProviderByName(c.Context(), providerName)
	if err != nil {
		if errors.Is(err, errors.ErrOAuthProviderNotFound) {
			return webutil.StatusNotFound(c)
		}
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	// Provider must be enabled and configured
	if !provider.Enabled || provider.ClientID == "" {
		return webutil.StatusNotFound(c)
	}

	// Generate state and PKCE verifier
	state, err := oauth.GenerateState()
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	verifier := oauth2.GenerateVerifier()

	// Store in short-lived HttpOnly cookies
	c.Cookie(&fiber.Cookie{
		Name:     "oauth_state",
		Value:    state,
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
		MaxAge:   300, // 5 minutes
	})
	c.Cookie(&fiber.Cookie{
		Name:     "pkce_verifier",
		Value:    verifier,
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
		MaxAge:   300,
	})

	// Build OAuth config
	var cfg *oauth2.Config
	redirectURL := c.BaseURL() + "/api/customer/oauth/" + providerName + "/callback"

	switch providerName {
	case "github":
		cfg = oauth.NewGitHubConfig(provider.ClientID, provider.ClientSecret, redirectURL)
	case "google":
		cfg = oauth.NewGoogleConfig(provider.ClientID, provider.ClientSecret, redirectURL)
	}

	authURL := cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
	return c.Redirect().Status(fiber.StatusTemporaryRedirect).To(authURL)
}

// OAuthCallback handles the OAuth provider redirect.
//
// @Summary      OAuth callback
// @Description  Handle OAuth2 callback, exchange code for token, create or link customer
// @Tags         Account
// @Param        provider path string true "Provider name"
// @Param        code query string true "Authorization code"
// @Param        state query string true "State parameter"
// @Success      302 "Redirect to /account"
// @Failure      401 {object} webutil.HTTPResponse "State mismatch or token exchange failed"
// @Failure      404 {object} webutil.HTTPResponse "Provider disabled or cabinet off"
// @Failure      500 {object} webutil.HTTPResponse "Internal error"
// @Router       /api/customer/oauth/{provider}/callback [get]
func OAuthCallback(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	providerName := c.Params("provider")
	if providerName != "github" && providerName != "google" {
		return webutil.StatusNotFound(c)
	}

	// Validate state
	state := c.Query("state")
	cookieState := c.Cookies("oauth_state")
	if state == "" || state != cookieState {
		return webutil.StatusBadRequest(c, "invalid state")
	}

	verifier := c.Cookies("pkce_verifier")

	// Clear OAuth cookies
	c.Cookie(&fiber.Cookie{Name: "oauth_state", MaxAge: -1})
	c.Cookie(&fiber.Cookie{Name: "pkce_verifier", MaxAge: -1})

	// Load provider config
	provider, err := db.OAuthProviderByName(c.Context(), providerName)
	if err != nil {
		if errors.Is(err, errors.ErrOAuthProviderNotFound) {
			return webutil.StatusNotFound(c)
		}
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	if !provider.Enabled || provider.ClientID == "" {
		return webutil.StatusNotFound(c)
	}

	// Build OAuth config
	var cfg *oauth2.Config
	redirectURL := c.BaseURL() + "/api/customer/oauth/" + providerName + "/callback"

	switch providerName {
	case "github":
		cfg = oauth.NewGitHubConfig(provider.ClientID, provider.ClientSecret, redirectURL)
	case "google":
		cfg = oauth.NewGoogleConfig(provider.ClientID, provider.ClientSecret, redirectURL)
	}

	// Exchange code + PKCE verifier for tokens
	token, err := cfg.Exchange(c.Context(), c.Query("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusBadRequest(c, "token exchange failed")
	}

	// Fetch user info from provider
	var providerUID, email string

	switch providerName {
	case "github":
		providerUID, email, err = oauth.FetchGitHubUser(c.Context(), token)
	case "google":
		rawIDToken, ok := token.Extra("id_token").(string)
		if !ok {
			return webutil.StatusBadRequest(c, "missing id_token")
		}
		providerUID, email, err = oauth.VerifyGoogleIDToken(c.Context(), rawIDToken, provider.ClientID)
	}

	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusBadRequest(c, "failed to fetch user info")
	}

	email = queries.NormalizeEmail(email)

	// Find or create customer
	customer, err := db.CustomerByOAuthUID(c.Context(), providerName, providerUID)
	if err != nil {
		if !errors.Is(err, errors.ErrCustomerNotFound) {
			log.ErrorStack(err)
			return webutil.StatusInternalServerError(c)
		}

		// OAuth identity not linked yet. Try finding by email.
		customer, err = db.CustomerByEmail(c.Context(), email)
		if err != nil {
			if !errors.Is(err, errors.ErrCustomerNotFound) {
				log.ErrorStack(err)
				return webutil.StatusInternalServerError(c)
			}

			// Create new customer (no password, active=true)
			customer, err = db.CreateCustomer(c.Context(), email, "", "")
			if err != nil {
				log.ErrorStack(err)
				return webutil.StatusInternalServerError(c)
			}
		}

		// Link OAuth identity to customer
		if err := db.LinkCustomerOAuth(c.Context(), customer.ID, providerName, providerUID, email); err != nil {
			log.ErrorStack(err)
			return webutil.StatusInternalServerError(c)
		}
	}

	// Issue customer session
	if err := issueCustomerSession(c, customer.ID); err != nil {
		return err
	}

	return c.Redirect().Status(fiber.StatusFound).To("/account")
}

// OAuthEnabledProviders returns list of enabled OAuth providers.
//
// @Summary      List enabled OAuth providers
// @Description  Returns provider names where enabled=true and client_id is set
// @Tags         Account
// @Produce      json
// @Success      200 {object} webutil.HTTPResponse "List of provider names"
// @Failure      404 {object} webutil.HTTPResponse "Cabinet disabled"
// @Failure      500 {object} webutil.HTTPResponse "Internal error"
// @Router       /api/customer/oauth/enabled [get]
func OAuthEnabledProviders(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	providers, err := db.OAuthEnabledProviders(c.Context())
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "Providers", map[string]any{
		"providers": providers,
	})
}
