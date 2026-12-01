package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"
	"github.com/QuantumNous/new-api/setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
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

const profileFieldTestDefinitions = `[
	{"key":"nickname","label":"Nickname","type":"text","user_editable":true,"show_in_list":false},
	{"key":"affiliation","label":"Affiliation","type":"text","user_editable":false,"show_in_list":true},
	{"key":"state","label":"State","type":"select","options":[{"value":"ATTENDING","label":"Attending"}],"user_editable":true,"show_in_list":true}
]`

type profileFieldsResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Definitions []setting.ProfileFieldDefinition `json:"definitions"`
		Values      map[string]string                `json:"values"`
	} `json:"data"`
}

func setupProfileFieldsTest(t *testing.T) *gorm.DB {
	t.Helper()
	db := setupManageUserTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.UserProfileField{}))
	require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString(profileFieldTestDefinitions))
	t.Cleanup(func() { _ = setting.UpdateProfileFieldDefinitionsByJsonString("[]") })
	return db
}

func createProfileFieldTestUser(t *testing.T, db *gorm.DB, username string, role int) model.User {
	t.Helper()
	user := model.User{Username: username, Role: role, Status: common.UserStatusEnabled, AffCode: username + "-aff"}
	require.NoError(t, db.Create(&user).Error)
	return user
}

// callProfileFieldsHandler runs handler as operator (id, role) against the path
// id targetId; an empty targetId models the self routes.
func callProfileFieldsHandler(t *testing.T, handler gin.HandlerFunc, method string, body string, operatorId int, operatorRole int, targetId string) *profileFieldsResponse {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(method, "/api/user/profile-fields", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("id", operatorId)
	c.Set("role", operatorRole)
	c.Set("username", "operator")
	c.Set(common.RequestIdKey, "profile-fields-test")
	if targetId != "" {
		c.Params = gin.Params{{Key: "id", Value: targetId}}
	}
	handler(c)
	var response profileFieldsResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	return &response
}

func TestGetSelfProfileFields(t *testing.T) {
	db := setupProfileFieldsTest(t)
	me := createProfileFieldTestUser(t, db, "pf-self", common.RoleCommonUser)
	other := createProfileFieldTestUser(t, db, "pf-other", common.RoleCommonUser)
	require.NoError(t, model.SetUserProfileFieldValues(me.Id, map[string]string{"affiliation": "SW", "state": "ATTENDING"}, model.ProfileFieldSourceOAuth))
	require.NoError(t, model.SetUserProfileFieldValues(other.Id, map[string]string{"nickname": "someone-else"}, model.ProfileFieldSourceUser))

	response := callProfileFieldsHandler(t, GetSelfProfileFields, http.MethodGet, "", me.Id, common.RoleCommonUser, "")
	require.True(t, response.Success, response.Message)
	require.Len(t, response.Data.Definitions, 3)
	assert.Equal(t, "nickname", response.Data.Definitions[0].Key)
	assert.Equal(t, map[string]string{"affiliation": "SW", "state": "ATTENDING"}, response.Data.Values)
}

func TestUpdateSelfProfileFields(t *testing.T) {
	db := setupProfileFieldsTest(t)
	me := createProfileFieldTestUser(t, db, "pf-self", common.RoleCommonUser)
	require.NoError(t, model.SetUserProfileFieldValues(me.Id, map[string]string{"affiliation": "SW"}, model.ProfileFieldSourceOAuth))
	update := func(body string) *profileFieldsResponse {
		return callProfileFieldsHandler(t, UpdateSelfProfileFields, http.MethodPut, body, me.Id, common.RoleCommonUser, "")
	}
	rows := func() map[string]model.UserProfileField {
		var all []model.UserProfileField
		require.NoError(t, db.Where("user_id = ?", me.Id).Find(&all).Error)
		byKey := map[string]model.UserProfileField{}
		for _, row := range all {
			byKey[row.FieldKey] = row
		}
		return byKey
	}

	response := update(`{"values":{"nickname":"  Neo  "}}`)
	require.True(t, response.Success, response.Message)
	assert.Equal(t, map[string]string{"affiliation": "SW", "nickname": "Neo"}, response.Data.Values)
	assert.Equal(t, model.ProfileFieldSourceUser, rows()["nickname"].Source)
	assert.Equal(t, "Neo", rows()["nickname"].Value)

	rejected := map[string]string{
		"read-only field":        `{"values":{"affiliation":"hacked"}}`,
		"undefined key":          `{"values":{"ghost":"x"}}`,
		"select outside options": `{"values":{"state":"OTHER"}}`,
		"mixed allowed+denied":   `{"values":{"nickname":"changed","affiliation":"hacked"}}`,
		"mixed valid+bad select": `{"values":{"nickname":"changed","state":"OTHER"}}`,
		"not json":               `{`,
		"missing values":         `{}`,
		"values not strings":     `{"values":{"nickname":true}}`,
	}
	for name, body := range rejected {
		response := update(body)
		assert.False(t, response.Success, name)
		assert.NotEmpty(t, response.Message, name)
		assert.Equal(t, "Neo", rows()["nickname"].Value, name)
		assert.Equal(t, "SW", rows()["affiliation"].Value, name)
		assert.NotContains(t, rows(), "state", name)
	}

	response = update(`{"values":{"state":"ATTENDING"}}`)
	require.True(t, response.Success, response.Message)
	assert.Equal(t, "ATTENDING", rows()["state"].Value)
}

func TestUpdateSelfProfileFieldsEmptyDeletes(t *testing.T) {
	db := setupProfileFieldsTest(t)
	me := createProfileFieldTestUser(t, db, "pf-self", common.RoleCommonUser)
	require.NoError(t, model.SetUserProfileFieldValues(me.Id, map[string]string{"nickname": "Neo"}, model.ProfileFieldSourceUser))

	response := callProfileFieldsHandler(t, UpdateSelfProfileFields, http.MethodPut, `{"values":{"nickname":""}}`, me.Id, common.RoleCommonUser, "")
	require.True(t, response.Success, response.Message)
	assert.Empty(t, response.Data.Values)
	var count int64
	require.NoError(t, db.Model(&model.UserProfileField{}).Where("user_id = ?", me.Id).Count(&count).Error)
	assert.Zero(t, count)
}

func TestUpdateUserProfileFieldsByAdmin(t *testing.T) {
	db := setupProfileFieldsTest(t)
	admin := createProfileFieldTestUser(t, db, "pf-admin", common.RoleAdminUser)
	target := createProfileFieldTestUser(t, db, "pf-target", common.RoleCommonUser)
	peer := createProfileFieldTestUser(t, db, "pf-peer-admin", common.RoleAdminUser)
	root := createProfileFieldTestUser(t, db, "pf-root", common.RoleRootUser)
	update := func(targetId string, body string) *profileFieldsResponse {
		return callProfileFieldsHandler(t, UpdateUserProfileFieldsByAdmin, http.MethodPut, body, admin.Id, common.RoleAdminUser, targetId)
	}
	countRows := func(userId int) int64 {
		var count int64
		require.NoError(t, db.Model(&model.UserProfileField{}).Where("user_id = ?", userId).Count(&count).Error)
		return count
	}

	response := update(strconv.Itoa(target.Id), `{"values":{"affiliation":"SW","state":"ATTENDING"}}`)
	require.True(t, response.Success, response.Message)
	assert.Equal(t, map[string]string{"affiliation": "SW", "state": "ATTENDING"}, response.Data.Values)
	var row model.UserProfileField
	require.NoError(t, db.Where("user_id = ? AND field_key = ?", target.Id, "affiliation").First(&row).Error)
	assert.Equal(t, model.ProfileFieldSourceAdmin, row.Source)

	var audits []model.AuditLog
	require.NoError(t, model.LOG_DB.Where("action = ?", "user.profile_fields.update").Find(&audits).Error)
	require.Len(t, audits, 1)
	assert.Equal(t, admin.Id, audits[0].UserId)
	assert.True(t, audits[0].Success)
	params, err := common.Marshal(audits[0].Other.Op.Params)
	require.NoError(t, err)
	assert.Contains(t, string(params), fmt.Sprintf(`"target_user_id":%d`, target.Id))
	assert.NotContains(t, string(params), "ATTENDING", "audit must record keys, not personal values")

	for name, tc := range map[string]struct{ id, body string }{
		"root target":        {strconv.Itoa(root.Id), `{"values":{"affiliation":"x"}}`},
		"peer admin target":  {strconv.Itoa(peer.Id), `{"values":{"affiliation":"x"}}`},
		"unknown user":       {"987654", `{"values":{"affiliation":"x"}}`},
		"non numeric id":     {"abc", `{"values":{"affiliation":"x"}}`},
		"undefined key":      {strconv.Itoa(target.Id), `{"values":{"ghost":"x"}}`},
		"bad select":         {strconv.Itoa(target.Id), `{"values":{"state":"OTHER"}}`},
		"valid plus invalid": {strconv.Itoa(target.Id), `{"values":{"nickname":"n","state":"OTHER"}}`},
		"not json":           {strconv.Itoa(target.Id), `{`},
	} {
		assert.False(t, update(tc.id, tc.body).Success, name)
	}
	assert.EqualValues(t, 0, countRows(root.Id))
	assert.EqualValues(t, 0, countRows(peer.Id))
	assert.EqualValues(t, 2, countRows(target.Id), "rejected requests must not write anything")
	require.NoError(t, model.LOG_DB.Where("action = ?", "user.profile_fields.update").Find(&audits).Error)
	assert.Len(t, audits, 1, "only the successful edit is audited as a profile field update")
}

func TestGetUserProfileFieldsByAdmin(t *testing.T) {
	db := setupProfileFieldsTest(t)
	admin := createProfileFieldTestUser(t, db, "pf-admin", common.RoleAdminUser)
	target := createProfileFieldTestUser(t, db, "pf-target", common.RoleCommonUser)
	root := createProfileFieldTestUser(t, db, "pf-root", common.RoleRootUser)
	require.NoError(t, model.SetUserProfileFieldValues(target.Id, map[string]string{"affiliation": "AI"}, model.ProfileFieldSourceOAuth))

	response := callProfileFieldsHandler(t, GetUserProfileFieldsByAdmin, http.MethodGet, "", admin.Id, common.RoleAdminUser, strconv.Itoa(target.Id))
	require.True(t, response.Success, response.Message)
	require.Len(t, response.Data.Definitions, 3)
	assert.Equal(t, map[string]string{"affiliation": "AI"}, response.Data.Values)

	assert.False(t, callProfileFieldsHandler(t, GetUserProfileFieldsByAdmin, http.MethodGet, "", admin.Id, common.RoleAdminUser, strconv.Itoa(root.Id)).Success)
	assert.False(t, callProfileFieldsHandler(t, GetUserProfileFieldsByAdmin, http.MethodGet, "", admin.Id, common.RoleAdminUser, "987654").Success)
}

type userListProfileFieldsResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Total int `json:"total"`
		Items []struct {
			Id            int               `json:"id"`
			ProfileFields map[string]string `json:"profile_fields"`
		} `json:"items"`
	} `json:"data"`
}

func callUserListHandler(t *testing.T, handler gin.HandlerFunc, target string) *userListProfileFieldsResponse {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	handler(c)
	var response userListProfileFieldsResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	return &response
}

func TestSearchUsersWithProfileFilterParams(t *testing.T) {
	db := setupProfileFieldsTest(t)
	attending := createProfileFieldTestUser(t, db, "pf-attending", common.RoleCommonUser)
	other := createProfileFieldTestUser(t, db, "pf-other", common.RoleCommonUser)
	require.NoError(t, model.SetUserProfileFieldValues(attending.Id, map[string]string{"state": "ATTENDING", "affiliation": "SW"}, model.ProfileFieldSourceOAuth))

	response := callUserListHandler(t, SearchUsers, "/api/user/search?keyword=&pf_state=ATTENDING&pf_affiliation=")
	require.True(t, response.Success, response.Message)
	require.Len(t, response.Data.Items, 1)
	assert.Equal(t, 1, response.Data.Total)
	assert.Equal(t, attending.Id, response.Data.Items[0].Id)
	assert.Equal(t, "ATTENDING", response.Data.Items[0].ProfileFields["state"])

	response = callUserListHandler(t, GetAllUsers, "/api/user/?p=1&page_size=10&sort_by=id&sort_order=asc")
	require.True(t, response.Success, response.Message)
	require.Len(t, response.Data.Items, 2)
	assert.Equal(t, map[string]string{"state": "ATTENDING", "affiliation": "SW"}, response.Data.Items[0].ProfileFields)
	assert.Equal(t, other.Id, response.Data.Items[1].Id)
	assert.Nil(t, response.Data.Items[1].ProfileFields)
}
