-- +goose Up
-- +goose StatementBegin
-- OAuth2 PKCE provider configurations for customer cabinet login.
-- Each row holds client ID + secret for one provider (github, google).
-- Enabled providers appear as sign-in options on the storefront.
CREATE TABLE oauth_provider (
	id            TEXT PRIMARY KEY NOT NULL,
	provider      TEXT UNIQUE NOT NULL,
	enabled       BOOLEAN DEFAULT FALSE NOT NULL,
	client_id     TEXT DEFAULT '' NOT NULL,
	client_secret TEXT DEFAULT '' NOT NULL,
	created       TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated       TIMESTAMP
);

-- Links customer accounts to their OAuth identities.
-- provider_uid is the stable identifier from the OAuth provider:
-- GitHub user ID (integer as text) or Google sub claim.
CREATE TABLE customer_oauth (
	id           TEXT PRIMARY KEY NOT NULL,
	customer_id  TEXT NOT NULL,
	provider     TEXT NOT NULL,
	provider_uid TEXT NOT NULL,
	email        TEXT NOT NULL,
	created      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(provider, provider_uid),
	FOREIGN KEY (customer_id) REFERENCES customer(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_customer_oauth_customer ON customer_oauth(customer_id);
CREATE INDEX IF NOT EXISTS idx_customer_oauth_provider ON customer_oauth(provider, provider_uid);

-- Seed disabled providers. Operator enables via admin and fills client credentials.
INSERT INTO oauth_provider VALUES ('oauth9gh4m2kx5pq', 'github', FALSE, '', '', CURRENT_TIMESTAMP, NULL)
	ON CONFLICT (provider) DO NOTHING;
INSERT INTO oauth_provider VALUES ('oauth7gg3n8ly6rs', 'google', FALSE, '', '', CURRENT_TIMESTAMP, NULL)
	ON CONFLICT (provider) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_customer_oauth_provider;
DROP INDEX IF EXISTS idx_customer_oauth_customer;
DROP TABLE IF EXISTS customer_oauth;
DROP TABLE IF EXISTS oauth_provider;
-- +goose StatementEnd
