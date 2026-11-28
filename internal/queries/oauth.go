package queries

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/shurco/mycart/internal/models"
	"github.com/shurco/mycart/pkg/errors"
	"github.com/shurco/mycart/pkg/security"
)

// OAuthProviders returns all configured OAuth providers.
func (q *CustomerQueries) OAuthProviders(ctx context.Context) ([]models.OAuthProvider, error) {
	query := fmt.Sprintf(
		`SELECT id, provider, enabled, client_id, client_secret, %s, %s
		 FROM oauth_provider
		 ORDER BY provider`,
		q.DB.Dialect().Epoch("created"), q.DB.Dialect().Epoch("updated"))

	rows, err := q.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var providers []models.OAuthProvider
	for rows.Next() {
		var p models.OAuthProvider
		var updated sql.NullInt64
		if err := rows.Scan(&p.ID, &p.Provider, &p.Enabled, &p.ClientID, &p.ClientSecret,
			&p.Created, &updated); err != nil {
			return nil, err
		}
		if updated.Valid {
			p.Updated = updated.Int64
		}
		providers = append(providers, p)
	}

	return providers, rows.Err()
}

// OAuthProviderByName returns a single provider by name (github, google).
func (q *CustomerQueries) OAuthProviderByName(ctx context.Context, provider string) (*models.OAuthProvider, error) {
	var p models.OAuthProvider
	var updated sql.NullInt64

	query := fmt.Sprintf(
		`SELECT id, provider, enabled, client_id, client_secret, %s, %s
		 FROM oauth_provider
		 WHERE provider = ?`,
		q.DB.Dialect().Epoch("created"), q.DB.Dialect().Epoch("updated"))

	err := q.DB.QueryRowContext(ctx, query, provider).Scan(
		&p.ID, &p.Provider, &p.Enabled, &p.ClientID, &p.ClientSecret,
		&p.Created, &updated)

	if err == sql.ErrNoRows {
		return nil, errors.ErrOAuthProviderNotFound
	}
	if err != nil {
		return nil, err
	}

	if updated.Valid {
		p.Updated = updated.Int64
	}

	return &p, nil
}

// UpdateOAuthProvider updates an existing provider's config.
func (q *CustomerQueries) UpdateOAuthProvider(ctx context.Context, provider string, enabled bool, clientID, clientSecret string) error {
	_, err := q.DB.ExecContext(ctx,
		`UPDATE oauth_provider
		 SET enabled = ?, client_id = ?, client_secret = ?, updated = CURRENT_TIMESTAMP
		 WHERE provider = ?`,
		enabled, clientID, clientSecret, provider)
	return err
}

// LinkCustomerOAuth links a customer account to an OAuth provider identity.
// Idempotent: re-linking the same (provider, provider_uid) updates the email.
func (q *CustomerQueries) LinkCustomerOAuth(ctx context.Context, customerID, provider, providerUID, email string) error {
	id := security.RandomString()

	_, err := q.DB.ExecContext(ctx,
		`INSERT INTO customer_oauth (id, customer_id, provider, provider_uid, email, created)
		 VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		 ON CONFLICT (provider, provider_uid) DO UPDATE
		 SET customer_id = ?, email = ?`,
		id, customerID, provider, providerUID, email, customerID, email)

	return err
}

// CustomerByOAuthUID finds a customer by their OAuth provider identity.
func (q *CustomerQueries) CustomerByOAuthUID(ctx context.Context, provider, providerUID string) (*models.Customer, error) {
	var c models.Customer
	var updated sql.NullInt64

	query := fmt.Sprintf(
		`SELECT c.id, c.email, c.password, c.name, c.active, %s, %s
		 FROM customer c
		 JOIN customer_oauth co ON co.customer_id = c.id
		 WHERE co.provider = ? AND co.provider_uid = ?`,
		q.DB.Dialect().Epoch("c.created"), q.DB.Dialect().Epoch("c.updated"))

	err := q.DB.QueryRowContext(ctx, query, provider, providerUID).Scan(
		&c.ID, &c.Email, &c.Password, &c.Name, &c.Active,
		&c.Created, &updated)

	if err == sql.ErrNoRows {
		return nil, errors.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}

	if updated.Valid {
		c.Updated = updated.Int64
	}

	return &c, nil
}

// OAuthEnabledProviders returns names of enabled providers with client_id configured.
func (q *CustomerQueries) OAuthEnabledProviders(ctx context.Context) ([]string, error) {
	rows, err := q.DB.QueryContext(ctx,
		`SELECT provider FROM oauth_provider
		 WHERE enabled = TRUE AND client_id != ''
		 ORDER BY provider`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var providers []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		providers = append(providers, name)
	}

	return providers, rows.Err()
}
