package oauth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

// NewGitHubConfig creates OAuth2 config for GitHub with PKCE.
func NewGitHubConfig(clientID, clientSecret, redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"read:user", "user:email"},
		Endpoint:     github.Endpoint,
	}
}

// NewGoogleConfig creates OAuth2 config for Google with PKCE.
func NewGoogleConfig(clientID, clientSecret, redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		Endpoint:     google.Endpoint,
	}
}

// GenerateState creates a random state parameter for CSRF protection.
func GenerateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// GitHubUser holds minimal user info from GitHub API.
type GitHubUser struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Login string `json:"login"`
}

// FetchGitHubUser retrieves user info from GitHub API using the access token.
func FetchGitHubUser(ctx context.Context, token *oauth2.Token) (uid string, email string, err error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return "", "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("github api: %d: %s", resp.StatusCode, body)
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return "", "", err
	}

	// GitHub user.email can be null if the user hasn't made it public.
	// In that case, fetch from /user/emails endpoint.
	if user.Email == "" {
		user.Email, err = fetchGitHubPrimaryEmail(ctx, token)
		if err != nil {
			return "", "", err
		}
	}

	return fmt.Sprintf("%d", user.ID), user.Email, nil
}

// fetchGitHubPrimaryEmail retrieves the user's primary email from GitHub.
func fetchGitHubPrimaryEmail(ctx context.Context, token *oauth2.Token) (string, error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(token))
	resp, err := client.Get("https://api.github.com/user/emails")
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("github emails api: %d", resp.StatusCode)
	}

	var emails []struct {
		Email   string `json:"email"`
		Primary bool   `json:"primary"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", err
	}

	for _, e := range emails {
		if e.Primary {
			return e.Email, nil
		}
	}

	if len(emails) > 0 {
		return emails[0].Email, nil
	}

	return "", fmt.Errorf("no email found")
}

// GoogleClaims holds minimal claims from Google ID token.
type GoogleClaims struct {
	Sub   string `json:"sub"`
	Email string `json:"email"`
}

// VerifyGoogleIDToken verifies the Google ID token and extracts user info.
func VerifyGoogleIDToken(ctx context.Context, rawIDToken, clientID string) (uid, email string, err error) {
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return "", "", err
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: clientID})
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return "", "", err
	}

	var claims GoogleClaims
	if err := idToken.Claims(&claims); err != nil {
		return "", "", err
	}

	return claims.Sub, claims.Email, nil
}
