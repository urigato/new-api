package setting

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func resetProfileFieldDefinitions(t *testing.T) {
	t.Helper()
	require.NoError(t, UpdateProfileFieldDefinitionsByJsonString("[]"))
	t.Cleanup(func() {
		require.NoError(t, UpdateProfileFieldDefinitionsByJsonString("[]"))
	})
}

func TestParseProfileFieldDefinitions(t *testing.T) {
	defs, err := ParseProfileFieldDefinitions("")
	require.NoError(t, err)
	require.Empty(t, defs)

	defs, err = ParseProfileFieldDefinitions(`[{"key":"state","label":"State","type":"select","options":[{"value":"ATTENDING","label":"Attending"}],"user_editable":false,"show_in_list":true}]`)
	require.NoError(t, err)
	require.Len(t, defs, 1)
	require.Equal(t, "state", defs[0].Key)

	invalid := map[string]string{
		"bad key":               `[{"key":"State","label":"x","type":"text"}]`,
		"key too long":          `[{"key":"a12345678901234567890123456789012","label":"x","type":"text"}]`,
		"duplicate key":         `[{"key":"a","label":"x","type":"text"},{"key":"a","label":"y","type":"text"}]`,
		"empty label":           `[{"key":"a","label":"","type":"text"}]`,
		"bad type":              `[{"key":"a","label":"x","type":"number"}]`,
		"select no option":      `[{"key":"a","label":"x","type":"select"}]`,
		"duplicate option":      `[{"key":"a","label":"x","type":"select","options":[{"value":"v","label":"1"},{"value":"v","label":"2"}]}]`,
		"options on text":       `[{"key":"a","label":"x","type":"text","options":[{"value":"v","label":"1"}]}]`,
		"not json":              `{`,
		"option leading space":  `[{"key":"a","label":"x","type":"select","options":[{"value":" v","label":"1"}]}]`,
		"option trailing space": `[{"key":"a","label":"x","type":"select","options":[{"value":"v ","label":"1"}]}]`,
		"option blank value":    `[{"key":"a","label":"x","type":"select","options":[{"value":"  ","label":"1"}]}]`,
	}
	for name, raw := range invalid {
		_, err := ParseProfileFieldDefinitions(raw)
		require.Error(t, err, name)
	}
}

func TestParseProfileFieldDefinitionsLimits(t *testing.T) {
	buildDefs := func(n int) string {
		items := make([]string, 0, n)
		for i := range n {
			items = append(items, `{"key":"k`+strings.Repeat("a", i%5)+string(rune('a'+i/5))+`","label":"x","type":"text"}`)
		}
		return "[" + strings.Join(items, ",") + "]"
	}
	_, err := ParseProfileFieldDefinitions(buildDefs(MaxProfileFieldDefinitions))
	require.NoError(t, err)
	_, err = ParseProfileFieldDefinitions(buildDefs(MaxProfileFieldDefinitions + 1))
	require.Error(t, err)

	buildOptions := func(n int) string {
		items := make([]string, 0, n)
		for i := range n {
			items = append(items, `{"value":"v`+strings.Repeat("x", i)+`","label":"l"}`)
		}
		return `[{"key":"a","label":"x","type":"select","options":[` + strings.Join(items, ",") + `]}]`
	}
	_, err = ParseProfileFieldDefinitions(buildOptions(MaxProfileFieldOptions))
	require.NoError(t, err)
	_, err = ParseProfileFieldDefinitions(buildOptions(MaxProfileFieldOptions + 1))
	require.Error(t, err)

	_, err = ParseProfileFieldDefinitions(`[{"key":"a","label":"` + strings.Repeat("한", MaxProfileFieldLabelLength) + `","type":"text"}]`)
	require.NoError(t, err)
	_, err = ParseProfileFieldDefinitions(`[{"key":"a","label":"` + strings.Repeat("한", MaxProfileFieldLabelLength+1) + `","type":"text"}]`)
	require.Error(t, err)
}

func TestUpdateProfileFieldDefinitionsRoundTrip(t *testing.T) {
	resetProfileFieldDefinitions(t)
	assert.Equal(t, "[]", ProfileFieldDefinitions2JsonString())

	raw := `[{"key":"state","label":"State","type":"select","options":[{"value":"ATTENDING","label":"Attending"}],"user_editable":false,"show_in_list":true}]`
	require.NoError(t, UpdateProfileFieldDefinitionsByJsonString(raw))

	def, ok := GetProfileFieldDefinition("state")
	require.True(t, ok)
	require.Equal(t, "State", def.Label)
	_, ok = GetProfileFieldDefinition("missing")
	require.False(t, ok)

	reparsed, err := ParseProfileFieldDefinitions(ProfileFieldDefinitions2JsonString())
	require.NoError(t, err)
	require.Equal(t, GetProfileFieldDefinitions(), reparsed)

	// A rejected update keeps the previous definitions.
	require.Error(t, UpdateProfileFieldDefinitionsByJsonString(`{`))
	_, ok = GetProfileFieldDefinition("state")
	require.True(t, ok)

	// Mutating returned copies must not change internal state.
	defs := GetProfileFieldDefinitions()
	defs[0].Label = "mutated"
	defs[0].Options[0].Label = "mutated"
	def, _ = GetProfileFieldDefinition("state")
	def.Options[0].Value = "mutated"
	stored, _ := GetProfileFieldDefinition("state")
	assert.Equal(t, "State", stored.Label)
	assert.Equal(t, "Attending", stored.Options[0].Label)
	assert.Equal(t, "ATTENDING", stored.Options[0].Value)
}

func TestNormalizeProfileFieldInput(t *testing.T) {
	text := ProfileFieldDefinition{Key: "a", Label: "A", Type: ProfileFieldTypeText}
	boolean := ProfileFieldDefinition{Key: "b", Label: "B", Type: ProfileFieldTypeBoolean}
	sel := ProfileFieldDefinition{Key: "c", Label: "C", Type: ProfileFieldTypeSelect, Options: []ProfileFieldOption{{Value: "ATTENDING", Label: "Attending"}}}

	got, err := NormalizeProfileFieldInput(text, "  hello  ")
	require.NoError(t, err)
	assert.Equal(t, "hello", got)
	_, err = NormalizeProfileFieldInput(text, strings.Repeat("a", MaxProfileFieldValueLength+1))
	require.Error(t, err)
	got, err = NormalizeProfileFieldInput(text, strings.Repeat("a", MaxProfileFieldValueLength))
	require.NoError(t, err)
	assert.Len(t, got, MaxProfileFieldValueLength)

	for _, v := range []string{"true", "false"} {
		got, err = NormalizeProfileFieldInput(boolean, v)
		require.NoError(t, err)
		assert.Equal(t, v, got)
	}
	_, err = NormalizeProfileFieldInput(boolean, "yes")
	require.Error(t, err)

	got, err = NormalizeProfileFieldInput(sel, "ATTENDING")
	require.NoError(t, err)
	assert.Equal(t, "ATTENDING", got)
	_, err = NormalizeProfileFieldInput(sel, "OTHER")
	require.Error(t, err)

	for _, def := range []ProfileFieldDefinition{text, boolean, sel} {
		got, err = NormalizeProfileFieldInput(def, "")
		require.NoError(t, err, def.Type)
		assert.Equal(t, "", got, def.Type)
	}
}
