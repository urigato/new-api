package controller

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"
	"github.com/QuantumNous/new-api/setting"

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

type updateProfileFieldsRequest struct {
	Values map[string]string `json:"values"`
}

func respondProfileFields(c *gin.Context, userId int) {
	values, err := model.GetUserProfileFieldValues(userId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"definitions": setting.GetProfileFieldDefinitions(),
			"values":      values,
		},
	})
}

// parseProfileFieldUpdates validates every submitted key and returns the
// normalized values only if all of them pass, so a request is all-or-nothing.
// A user edit (adminEdit=false) is limited to user_editable fields; an admin
// edit skips that check but validates types the same way. It writes the error
// response itself and reports false on failure.
func parseProfileFieldUpdates(c *gin.Context, adminEdit bool) (map[string]string, bool) {
	var request updateProfileFieldsRequest
	if err := common.DecodeJson(c.Request.Body, &request); err != nil || request.Values == nil {
		common.ApiErrorMsg(c, "invalid request body, expected {\"values\": {...}}")
		return nil, false
	}
	normalized := make(map[string]string, len(request.Values))
	for _, key := range slices.Sorted(maps.Keys(request.Values)) {
		def, ok := setting.GetProfileFieldDefinition(key)
		if !ok {
			common.ApiErrorMsg(c, fmt.Sprintf("unknown profile field %q", key))
			return nil, false
		}
		if !adminEdit && !def.UserEditable {
			common.ApiErrorMsg(c, fmt.Sprintf("profile field %q cannot be edited by the user", key))
			return nil, false
		}
		value, err := setting.NormalizeProfileFieldInput(def, request.Values[key])
		if err != nil {
			common.ApiError(c, err)
			return nil, false
		}
		normalized[key] = value
	}
	return normalized, true
}

// loadManagedProfileFieldUser resolves the :id path user and applies the same
// role rule as the other admin user endpoints. It writes the error response
// itself and reports false on failure.
func loadManagedProfileFieldUser(c *gin.Context) (*model.User, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return nil, false
	}
	user, err := model.GetUserById(id, false)
	if err != nil {
		common.ApiError(c, err)
		return nil, false
	}
	if !canManageTargetRole(c.GetInt("role"), user.Role) {
		common.ApiErrorI18n(c, i18n.MsgUserNoPermissionSameLevel)
		return nil, false
	}
	return user, true
}

func GetSelfProfileFields(c *gin.Context) {
	respondProfileFields(c, c.GetInt("id"))
}

func UpdateSelfProfileFields(c *gin.Context) {
	values, ok := parseProfileFieldUpdates(c, false)
	if !ok {
		return
	}
	userId := c.GetInt("id")
	if err := model.SetUserProfileFieldValues(userId, values, model.ProfileFieldSourceUser); err != nil {
		common.ApiError(c, err)
		return
	}
	respondProfileFields(c, userId)
}

func GetUserProfileFieldsByAdmin(c *gin.Context) {
	user, ok := loadManagedProfileFieldUser(c)
	if !ok {
		return
	}
	respondProfileFields(c, user.Id)
}

func UpdateUserProfileFieldsByAdmin(c *gin.Context) {
	user, ok := loadManagedProfileFieldUser(c)
	if !ok {
		return
	}
	values, ok := parseProfileFieldUpdates(c, true)
	if !ok {
		return
	}
	if err := model.SetUserProfileFieldValues(user.Id, values, model.ProfileFieldSourceAdmin); err != nil {
		common.ApiError(c, err)
		return
	}
	// Keys only: the values are personal data and stay out of the audit log.
	recordManageAuditFor(c, user.Id, "user.profile_fields.update", map[string]any{
		"username": user.Username,
		"id":       user.Id,
		"fields":   strings.Join(slices.Sorted(maps.Keys(values)), ", "),
	})
	respondProfileFields(c, user.Id)
}

// parseProfileFieldFilters reads pf_<key> query parameters in key order.
// Empty values are skipped; the model ignores keys that are not defined.
func parseProfileFieldFilters(c *gin.Context) []model.ProfileFieldFilter {
	query := c.Request.URL.Query()
	var filters []model.ProfileFieldFilter
	for _, param := range slices.Sorted(maps.Keys(query)) {
		key, ok := strings.CutPrefix(param, "pf_")
		if !ok {
			continue
		}
		value := strings.TrimSpace(query.Get(param))
		if key == "" || value == "" {
			continue
		}
		filters = append(filters, model.ProfileFieldFilter{Key: key, Value: value})
	}
	return filters
}
