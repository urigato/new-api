package controller

import (
	"fmt"

	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"

	"github.com/gin-gonic/gin"
)

// syncOAuthProfileFields copies the provider's userinfo values into the user's
// profile fields. Only custom (generic) providers carry mappings. A failure is
// logged and swallowed because it must never fail the login.
func syncOAuthProfileFields(c *gin.Context, provider oauth.Provider, oauthUser *oauth.OAuthUser, userId int) {
	custom, ok := provider.(*oauth.GenericOAuthProvider)
	if !ok || oauthUser == nil || userId == 0 {
		return
	}
	config := custom.GetConfig()
	if err := model.SyncUserProfileFieldsFromOAuth(userId, config.ProfileFieldMappings, oauthUser.RawUserInfo); err != nil {
		logger.LogWarn(c, fmt.Sprintf("profile field sync failed: provider=%s user_id=%d: %s", config.Slug, userId, err.Error()))
	}
}
