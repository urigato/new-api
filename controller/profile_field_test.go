package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSyncOAuthProfileFieldsNeverFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	newContext := func() (*gin.Context, *httptest.ResponseRecorder) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
		return c, recorder
	}
	oauthUser := &oauth.OAuthUser{ProviderUserID: "1", RawUserInfo: `{"affiliation":"SW"}`}

	t.Run("broken mapping JSON neither panics nor writes a response", func(t *testing.T) {
		provider := oauth.NewGenericOAuthProvider(&model.CustomOAuthProvider{Slug: "broken", ProfileFieldMappings: "{"})
		c, recorder := newContext()
		require.NotPanics(t, func() { syncOAuthProfileFields(c, provider, oauthUser, 1) })
		assert.False(t, c.Writer.Written())
		assert.Empty(t, recorder.Body.String())
	})

	t.Run("built-in provider does nothing", func(t *testing.T) {
		c, recorder := newContext()
		require.NotPanics(t, func() { syncOAuthProfileFields(c, &oauth.GitHubProvider{}, oauthUser, 1) })
		assert.False(t, c.Writer.Written())
		assert.Empty(t, recorder.Body.String())
	})
}
