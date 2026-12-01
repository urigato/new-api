package model

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const profileFieldSyncDefinitions = `[
	{"key":"affiliation","label":"Affiliation","type":"text","user_editable":false,"show_in_list":true},
	{"key":"state","label":"State","type":"select","options":[{"value":"ATTENDING","label":"Attending"}],"user_editable":false,"show_in_list":true},
	{"key":"is_faculty","label":"Faculty","type":"boolean","user_editable":false,"show_in_list":true}
]`

const profileFieldSyncUserInfo = `{"affiliation":"SW","state":"LEAVE","isFaculty":false,"roles":["a"],"nested":{"dept":"CS"},"nothing":null,"blank":""}`

func setupProfileFieldSyncTest(t *testing.T) {
	t.Helper()
	setupProfileFieldTest(t)
	require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString(profileFieldSyncDefinitions))
}

func syncValuesToMap(values []ProfileFieldSyncValue) map[string]string {
	result := make(map[string]string, len(values))
	for _, value := range values {
		result[value.FieldKey] = value.Value
	}
	return result
}

func TestExtractProfileFieldSyncValues(t *testing.T) {
	setupProfileFieldSyncTest(t)
	defs := setting.GetProfileFieldDefinitions()

	tests := []struct {
		name    string
		mapping ProfileFieldMapping
		want    string // empty means skipped
	}{
		{"plain path", ProfileFieldMapping{FieldKey: "affiliation", Path: "affiliation", Sync: ProfileFieldSyncAlways}, "SW"},
		{"nested path", ProfileFieldMapping{FieldKey: "affiliation", Path: "nested.dept", Sync: ProfileFieldSyncAlways}, "CS"},
		{"select keeps raw value outside options", ProfileFieldMapping{FieldKey: "state", Path: "state", Sync: ProfileFieldSyncAlways}, "LEAVE"},
		{"boolean false", ProfileFieldMapping{FieldKey: "is_faculty", Path: "isFaculty", Sync: ProfileFieldSyncAlways}, "false"},
		{"boolean from non-boolean text", ProfileFieldMapping{FieldKey: "is_faculty", Path: "affiliation", Sync: ProfileFieldSyncAlways}, ""},
		{"array skipped", ProfileFieldMapping{FieldKey: "affiliation", Path: "roles", Sync: ProfileFieldSyncAlways}, ""},
		{"object skipped", ProfileFieldMapping{FieldKey: "affiliation", Path: "nested", Sync: ProfileFieldSyncAlways}, ""},
		{"null skipped", ProfileFieldMapping{FieldKey: "affiliation", Path: "nothing", Sync: ProfileFieldSyncAlways}, ""},
		{"empty string skipped", ProfileFieldMapping{FieldKey: "affiliation", Path: "blank", Sync: ProfileFieldSyncAlways}, ""},
		{"missing path skipped", ProfileFieldMapping{FieldKey: "affiliation", Path: "missing", Sync: ProfileFieldSyncAlways}, ""},
		{"field deleted from definitions skipped", ProfileFieldMapping{FieldKey: "removed", Path: "affiliation", Sync: ProfileFieldSyncAlways}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractProfileFieldSyncValues(defs, []ProfileFieldMapping{tt.mapping}, profileFieldSyncUserInfo)
			if tt.want == "" {
				assert.Empty(t, got)
				return
			}
			require.Len(t, got, 1)
			assert.Equal(t, tt.mapping.FieldKey, got[0].FieldKey)
			assert.Equal(t, tt.want, got[0].Value)
			assert.Equal(t, tt.mapping.Sync, got[0].Sync)
		})
	}
}

func TestExtractProfileFieldSyncValuesBooleanNormalization(t *testing.T) {
	setupProfileFieldSyncTest(t)
	defs := setting.GetProfileFieldDefinitions()
	mappings := []ProfileFieldMapping{{FieldKey: "is_faculty", Path: "v", Sync: ProfileFieldSyncAlways}}

	tests := map[string]string{
		`{"v":true}`:    "true",
		`{"v":"TRUE"}`:  "true",
		`{"v":"1"}`:     "true",
		`{"v":"0"}`:     "false",
		`{"v":"False"}`: "false",
		`{"v":"maybe"}`: "",
	}
	for raw, want := range tests {
		got := ExtractProfileFieldSyncValues(defs, mappings, raw)
		if want == "" {
			assert.Empty(t, got, raw)
			continue
		}
		require.Len(t, got, 1, raw)
		assert.Equal(t, want, got[0].Value, raw)
	}
}

// Review focus 3: values over 255 characters are cut on a rune boundary.
func TestExtractProfileFieldSyncValuesTruncatesOnRuneBoundary(t *testing.T) {
	setupProfileFieldSyncTest(t)
	defs := setting.GetProfileFieldDefinitions()
	mappings := []ProfileFieldMapping{{FieldKey: "affiliation", Path: "v", Sync: ProfileFieldSyncAlways}}

	for name, unit := range map[string]string{"korean": "가", "emoji": "😀"} {
		long := strings.Repeat(unit, 300)
		got := ExtractProfileFieldSyncValues(defs, mappings, `{"v":"`+long+`"}`)
		require.Len(t, got, 1, name)
		assert.True(t, utf8.ValidString(got[0].Value), name)
		assert.Equal(t, 255, utf8.RuneCountInString(got[0].Value), name)
		assert.Equal(t, strings.Repeat(unit, 255), got[0].Value, name)
	}
}

// Review focus 2: an empty or non-JSON userinfo body yields nothing.
func TestExtractProfileFieldSyncValuesInvalidUserInfo(t *testing.T) {
	setupProfileFieldSyncTest(t)
	defs := setting.GetProfileFieldDefinitions()
	mappings := []ProfileFieldMapping{{FieldKey: "affiliation", Path: "affiliation", Sync: ProfileFieldSyncAlways}}

	for _, raw := range []string{"", "   ", "not json", "affiliation=SW"} {
		assert.Empty(t, ExtractProfileFieldSyncValues(defs, mappings, raw), raw)
	}
}

func TestSyncUserProfileFieldsFromOAuth(t *testing.T) {
	const mappingsJSON = `[{"field_key":"affiliation","path":"affiliation","sync":"always"},{"field_key":"state","path":"state","sync":"once"}]`

	t.Run("always overwrites and records oauth source", func(t *testing.T) {
		setupProfileFieldSyncTest(t)
		require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "Old"}, ProfileFieldSourceAdmin))

		require.NoError(t, SyncUserProfileFieldsFromOAuth(1, mappingsJSON, profileFieldSyncUserInfo))

		rows := profileFieldRows(t, 1, "affiliation")
		require.Len(t, rows, 1)
		assert.Equal(t, "SW", rows[0].Value)
		assert.Equal(t, ProfileFieldSourceOAuth, rows[0].Source)
	})

	t.Run("once writes only when absent", func(t *testing.T) {
		setupProfileFieldSyncTest(t)
		require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"state": "ATTENDING"}, ProfileFieldSourceUser))

		require.NoError(t, SyncUserProfileFieldsFromOAuth(1, mappingsJSON, profileFieldSyncUserInfo))
		rows := profileFieldRows(t, 1, "state")
		require.Len(t, rows, 1)
		assert.Equal(t, "ATTENDING", rows[0].Value)
		assert.Equal(t, ProfileFieldSourceUser, rows[0].Source)

		require.NoError(t, SyncUserProfileFieldsFromOAuth(2, mappingsJSON, profileFieldSyncUserInfo))
		rows = profileFieldRows(t, 2, "state")
		require.Len(t, rows, 1)
		assert.Equal(t, "LEAVE", rows[0].Value)
		assert.Equal(t, ProfileFieldSourceOAuth, rows[0].Source)
	})

	t.Run("absent userinfo value keeps existing value", func(t *testing.T) {
		setupProfileFieldSyncTest(t)
		require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "Keep"}, ProfileFieldSourceOAuth))

		require.NoError(t, SyncUserProfileFieldsFromOAuth(1, mappingsJSON, `{"state":"LEAVE"}`))

		rows := profileFieldRows(t, 1, "affiliation")
		require.Len(t, rows, 1)
		assert.Equal(t, "Keep", rows[0].Value)
	})

	t.Run("empty mappings write nothing", func(t *testing.T) {
		setupProfileFieldSyncTest(t)
		require.NoError(t, SyncUserProfileFieldsFromOAuth(1, "", profileFieldSyncUserInfo))
		require.NoError(t, SyncUserProfileFieldsFromOAuth(1, "  ", profileFieldSyncUserInfo))
		var count int64
		require.NoError(t, DB.Model(&UserProfileField{}).Count(&count).Error)
		assert.Zero(t, count)
	})

	t.Run("broken mappings return error and write nothing", func(t *testing.T) {
		setupProfileFieldSyncTest(t)
		require.Error(t, SyncUserProfileFieldsFromOAuth(1, "{", profileFieldSyncUserInfo))
		var count int64
		require.NoError(t, DB.Model(&UserProfileField{}).Count(&count).Error)
		assert.Zero(t, count)
	})
}

// Review focus 1: a mapping whose field was deleted is skipped; the rest still sync.
func TestSyncUserProfileFieldsFromOAuthSkipsDeletedField(t *testing.T) {
	setupProfileFieldSyncTest(t)
	mappingsJSON := `[{"field_key":"removed","path":"affiliation","sync":"always"},{"field_key":"affiliation","path":"affiliation","sync":"always"}]`

	require.NoError(t, SyncUserProfileFieldsFromOAuth(1, mappingsJSON, profileFieldSyncUserInfo))

	var rows []UserProfileField
	require.NoError(t, DB.Where("user_id = ?", 1).Find(&rows).Error)
	require.Len(t, rows, 1)
	assert.Equal(t, "affiliation", rows[0].FieldKey)
	assert.Equal(t, "SW", rows[0].Value)
}

// Review focus 2: an empty or non-JSON userinfo body writes nothing and returns nil.
func TestSyncUserProfileFieldsFromOAuthInvalidUserInfo(t *testing.T) {
	setupProfileFieldSyncTest(t)
	mappingsJSON := `[{"field_key":"affiliation","path":"affiliation","sync":"always"}]`

	for _, raw := range []string{"", "not json"} {
		require.NoError(t, SyncUserProfileFieldsFromOAuth(1, mappingsJSON, raw), raw)
	}
	var count int64
	require.NoError(t, DB.Model(&UserProfileField{}).Count(&count).Error)
	assert.Zero(t, count)
}
