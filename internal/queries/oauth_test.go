package queries

import (
	"testing"

	"github.com/shurco/mycart/internal/models"
	"github.com/shurco/mycart/pkg/errors"
)

func TestOAuthProviders(t *testing.T) {
	db, ctx := bootstrap(t)

	providers, err := db.OAuthProviders(ctx)
	if err != nil {
		t.Fatalf("OAuthProviders: %v", err)
	}

	// Migration seeds github + google, both disabled
	if len(providers) != 2 {
		t.Fatalf("got %d providers, want 2", len(providers))
	}

	var github, google *models.OAuthProvider
	for i := range providers {
		switch providers[i].Provider {
		case "github":
			github = &providers[i]
		case "google":
			google = &providers[i]
		}
	}

	if github == nil || google == nil {
		t.Fatal("missing seeded providers")
	}
	if github.Enabled || google.Enabled {
		t.Error("seeded providers should be disabled")
	}
	if github.ClientID != "" || github.ClientSecret != "" {
		t.Error("github should have empty credentials")
	}
}

func TestOAuthProviderByName(t *testing.T) {
	db, ctx := bootstrap(t)

	provider, err := db.OAuthProviderByName(ctx, "github")
	if err != nil {
		t.Fatalf("OAuthProviderByName(github): %v", err)
	}
	if provider.Provider != "github" {
		t.Errorf("provider = %q, want github", provider.Provider)
	}

	_, err = db.OAuthProviderByName(ctx, "nonexistent")
	if !errors.Is(err, errors.ErrOAuthProviderNotFound) {
		t.Errorf("unknown provider: got %v, want ErrOAuthProviderNotFound", err)
	}
}

func TestUpdateOAuthProvider(t *testing.T) {
	db, ctx := bootstrap(t)

	// Enable github with credentials
	err := db.UpdateOAuthProvider(ctx, "github", true, "test_client_id", "test_secret")
	if err != nil {
		t.Fatalf("UpdateOAuthProvider: %v", err)
	}

	provider, err := db.OAuthProviderByName(ctx, "github")
	if err != nil {
		t.Fatalf("OAuthProviderByName after update: %v", err)
	}

	if !provider.Enabled {
		t.Error("provider should be enabled")
	}
	if provider.ClientID != "test_client_id" {
		t.Errorf("client_id = %q, want test_client_id", provider.ClientID)
	}
	if provider.ClientSecret != "test_secret" {
		t.Errorf("client_secret = %q, want test_secret", provider.ClientSecret)
	}

	// Disable it
	err = db.UpdateOAuthProvider(ctx, "github", false, "", "")
	if err != nil {
		t.Fatalf("UpdateOAuthProvider disable: %v", err)
	}

	provider, err = db.OAuthProviderByName(ctx, "github")
	if err != nil {
		t.Fatalf("OAuthProviderByName after disable: %v", err)
	}
	if provider.Enabled {
		t.Error("provider should be disabled")
	}
}

func TestLinkCustomerOAuth(t *testing.T) {
	db, ctx := bootstrap(t)

	// Create customer first
	customer, err := db.CreateCustomer(ctx, "oauth@test.com", "Pass123", "OAuth User")
	if err != nil {
		t.Fatalf("CreateCustomer: %v", err)
	}

	// Link to GitHub
	err = db.LinkCustomerOAuth(ctx, customer.ID, "github", "12345", "oauth@test.com")
	if err != nil {
		t.Fatalf("LinkCustomerOAuth: %v", err)
	}

	// Same link again is idempotent
	err = db.LinkCustomerOAuth(ctx, customer.ID, "github", "12345", "oauth@test.com")
	if err != nil {
		t.Fatalf("LinkCustomerOAuth idempotent: %v", err)
	}

	// Different provider, same customer
	err = db.LinkCustomerOAuth(ctx, customer.ID, "google", "sub-67890", "oauth@test.com")
	if err != nil {
		t.Fatalf("LinkCustomerOAuth google: %v", err)
	}
}

func TestCustomerByOAuthUID(t *testing.T) {
	db, ctx := bootstrap(t)

	customer, err := db.CreateCustomer(ctx, "linked@test.com", "Pass123", "Linked")
	if err != nil {
		t.Fatalf("CreateCustomer: %v", err)
	}

	err = db.LinkCustomerOAuth(ctx, customer.ID, "github", "99999", "linked@test.com")
	if err != nil {
		t.Fatalf("LinkCustomerOAuth: %v", err)
	}

	// Lookup by OAuth UID
	found, err := db.CustomerByOAuthUID(ctx, "github", "99999")
	if err != nil {
		t.Fatalf("CustomerByOAuthUID: %v", err)
	}
	if found.ID != customer.ID {
		t.Errorf("customer_id = %s, want %s", found.ID, customer.ID)
	}
	if found.Email != "linked@test.com" {
		t.Errorf("email = %s, want linked@test.com", found.Email)
	}

	// Unknown UID
	_, err = db.CustomerByOAuthUID(ctx, "github", "00000")
	if !errors.Is(err, errors.ErrCustomerNotFound) {
		t.Errorf("unknown UID: got %v, want ErrCustomerNotFound", err)
	}

	// Wrong provider
	_, err = db.CustomerByOAuthUID(ctx, "google", "99999")
	if !errors.Is(err, errors.ErrCustomerNotFound) {
		t.Errorf("wrong provider: got %v, want ErrCustomerNotFound", err)
	}
}

func TestOAuthEnabledProviders(t *testing.T) {
	db, ctx := bootstrap(t)

	// Initially none enabled
	enabled, err := db.OAuthEnabledProviders(ctx)
	if err != nil {
		t.Fatalf("OAuthEnabledProviders: %v", err)
	}
	if len(enabled) != 0 {
		t.Errorf("got %d enabled, want 0", len(enabled))
	}

	// Enable github with client_id
	err = db.UpdateOAuthProvider(ctx, "github", true, "gh_client", "gh_secret")
	if err != nil {
		t.Fatalf("UpdateOAuthProvider github: %v", err)
	}

	enabled, err = db.OAuthEnabledProviders(ctx)
	if err != nil {
		t.Fatalf("OAuthEnabledProviders after enable: %v", err)
	}
	if len(enabled) != 1 || enabled[0] != "github" {
		t.Errorf("enabled = %v, want [github]", enabled)
	}

	// Enable google
	err = db.UpdateOAuthProvider(ctx, "google", true, "gg_client", "gg_secret")
	if err != nil {
		t.Fatalf("UpdateOAuthProvider google: %v", err)
	}

	enabled, err = db.OAuthEnabledProviders(ctx)
	if err != nil {
		t.Fatalf("OAuthEnabledProviders both: %v", err)
	}
	if len(enabled) != 2 {
		t.Errorf("got %d enabled, want 2", len(enabled))
	}

	// Enabled but blank client_id doesn't count
	err = db.UpdateOAuthProvider(ctx, "github", true, "", "")
	if err != nil {
		t.Fatalf("UpdateOAuthProvider blank: %v", err)
	}

	enabled, err = db.OAuthEnabledProviders(ctx)
	if err != nil {
		t.Fatalf("OAuthEnabledProviders after blank: %v", err)
	}
	// Should only have google now
	if len(enabled) != 1 || enabled[0] != "google" {
		t.Errorf("enabled = %v, want [google]", enabled)
	}
}
