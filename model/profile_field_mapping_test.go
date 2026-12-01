package model

import (
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testMappingDefinitions = `[
	{"key":"affiliation","label":"Affiliation","type":"text","user_editable":false,"show_in_list":true},
	{"key":"nickname","label":"Nickname","type":"text","user_editable":true,"show_in_list":false}
]`

func setupProfileFieldMappingTest(t *testing.T) {
	t.Helper()
	require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString(testMappingDefinitions))
	require.NoError(t, DB.Exec("DELETE FROM custom_oauth_providers").Error)
	t.Cleanup(func() {
		require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString("[]"))
		DB.Exec("DELETE FROM custom_oauth_providers")
	})
}

func newMappingTestProvider(slug string, mappings string) *CustomOAuthProvider {
	return &CustomOAuthProvider{
		Name:                  "Test Provider",
		Slug:                  slug,
		ClientId:              "client",
		AuthorizationEndpoint: "https://idp.example.com/authorize",
		TokenEndpoint:         "https://idp.example.com/token",
		UserInfoEndpoint:      "https://idp.example.com/userinfo",
		ProfileFieldMappings:  mappings,
	}
}

func TestParseProfileFieldMappings(t *testing.T) {
	for _, raw := range []string{"", "   ", "\n\t"} {
		mappings, err := ParseProfileFieldMappings(raw)
		require.NoError(t, err)
		assert.Nil(t, mappings)
	}

	mappings, err := ParseProfileFieldMappings(`[{"field_key":"affiliation","path":"a.b","sync":"always"},{"field_key":"nickname","path":"nick","sync":"once"}]`)
	require.NoError(t, err)
	assert.Equal(t, []ProfileFieldMapping{
		{FieldKey: "affiliation", Path: "a.b", Sync: ProfileFieldSyncAlways},
		{FieldKey: "nickname", Path: "nick", Sync: ProfileFieldSyncOnce},
	}, mappings)

	_, err = ParseProfileFieldMappings(`{`)
	require.Error(t, err)
}

func TestValidateCustomOAuthProviderMappings(t *testing.T) {
	setupProfileFieldMappingTest(t)

	invalid := map[string]string{
		"unknown field_key":  `[{"field_key":"ghost","path":"x","sync":"always"}]`,
		"duplicate key":      `[{"field_key":"affiliation","path":"x","sync":"always"},{"field_key":"affiliation","path":"y","sync":"once"}]`,
		"empty path":         `[{"field_key":"affiliation","path":"","sync":"always"}]`,
		"path too long":      `[{"field_key":"affiliation","path":"` + strings.Repeat("a", MaxProfileFieldPathLength+1) + `","sync":"always"}]`,
		"bad sync":           `[{"field_key":"affiliation","path":"x","sync":"sometimes"}]`,
		"always on editable": `[{"field_key":"nickname","path":"x","sync":"always"}]`,
		"not json":           `{`,
	}
	for name, raw := range invalid {
		require.Error(t, validateCustomOAuthProvider(newMappingTestProvider("p", raw)), name)
	}

	valid := map[string]string{
		"empty":               ``,
		"always on read-only": `[{"field_key":"affiliation","path":"x","sync":"always"}]`,
		"once on editable":    `[{"field_key":"nickname","path":"x","sync":"once"}]`,
		"max length path":     `[{"field_key":"affiliation","path":"` + strings.Repeat("a", MaxProfileFieldPathLength) + `","sync":"always"}]`,
	}
	for name, raw := range valid {
		require.NoError(t, validateCustomOAuthProvider(newMappingTestProvider("p", raw)), name)
	}
}

func TestValidateProfileFieldDefinitionsOptionConflict(t *testing.T) {
	setupProfileFieldMappingTest(t)

	provider := newMappingTestProvider("kmu-conflict", `[{"field_key":"affiliation","path":"affiliation","sync":"always"}]`)
	require.NoError(t, CreateCustomOAuthProvider(provider))

	editable := `[
		{"key":"affiliation","label":"Affiliation","type":"text","user_editable":true,"show_in_list":true},
		{"key":"nickname","label":"Nickname","type":"text","user_editable":true,"show_in_list":false}
	]`
	err := ValidateProfileFieldDefinitionsOption(editable)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "affiliation")
	assert.Contains(t, err.Error(), "kmu-conflict")

	// Dropping the mapped field from the definitions is allowed.
	require.NoError(t, ValidateProfileFieldDefinitionsOption(`[{"key":"nickname","label":"Nickname","type":"text","user_editable":true,"show_in_list":false}]`))
	// Keeping it read-only is allowed too.
	require.NoError(t, ValidateProfileFieldDefinitionsOption(testMappingDefinitions))
	// Plain definition errors still surface.
	require.Error(t, ValidateProfileFieldDefinitionsOption(`{`))
}
