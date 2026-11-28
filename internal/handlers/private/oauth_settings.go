package handlers

import (
	"github.com/gofiber/fiber/v3"

	"github.com/shurco/mycart/internal/models"
	"github.com/shurco/mycart/internal/queries"
	"github.com/shurco/mycart/pkg/logging"
	"github.com/shurco/mycart/pkg/webutil"
)

// GetOAuthSettings returns current OAuth provider configurations.
//
// @Summary      Get OAuth settings
// @Description  Returns GitHub and Google OAuth provider configs (secrets redacted)
// @Tags         Settings
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} models.OAuthSettings
// @Failure      401 {object} webutil.HTTPResponse
// @Failure      500 {object} webutil.HTTPResponse
// @Router       /api/_/settings/oauth [get]
func GetOAuthSettings(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	providers, err := db.OAuthProviders(c.Context())
	if err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	settings := models.OAuthSettings{}
	for _, p := range providers {
		cfg := models.OAuthProviderConfig{
			Enabled:  p.Enabled,
			ClientID: p.ClientID,
			// Secret redacted on read
		}

		switch p.Provider {
		case "github":
			settings.GitHub = cfg
		case "google":
			settings.Google = cfg
		}
	}

	return webutil.StatusOK(c, "OAuthSettings", settings)
}

// UpdateOAuthSettings updates OAuth provider configurations.
//
// @Summary      Update OAuth settings
// @Description  Updates GitHub and Google OAuth provider configs
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        settings body models.OAuthSettings true "OAuth settings"
// @Success      200 {object} webutil.HTTPResponse
// @Failure      400 {object} webutil.HTTPResponse
// @Failure      401 {object} webutil.HTTPResponse
// @Failure      500 {object} webutil.HTTPResponse
// @Router       /api/_/settings/oauth [put]
func UpdateOAuthSettings(c fiber.Ctx) error {
	db := queries.DB()
	log := logging.New()

	var settings models.OAuthSettings
	if err := c.Bind().Body(&settings); err != nil {
		log.ErrorStack(err)
		return webutil.StatusBadRequest(c, err.Error())
	}

	if err := settings.Validate(); err != nil {
		log.ErrorStack(err)
		return webutil.StatusBadRequest(c, err.Error())
	}

	// Update GitHub
	if err := db.UpdateOAuthProvider(c.Context(), "github",
		settings.GitHub.Enabled, settings.GitHub.ClientID, settings.GitHub.ClientSecret); err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	// Update Google
	if err := db.UpdateOAuthProvider(c.Context(), "google",
		settings.Google.Enabled, settings.Google.ClientID, settings.Google.ClientSecret); err != nil {
		log.ErrorStack(err)
		return webutil.StatusInternalServerError(c)
	}

	return webutil.StatusOK(c, "Updated", nil)
}
