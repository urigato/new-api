package model

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"
)

const (
	ProfileFieldSyncAlways = "always"
	ProfileFieldSyncOnce   = "once"

	MaxProfileFieldPathLength = 128
)

// ProfileFieldMapping maps a userinfo path of one OAuth provider to a profile field.
type ProfileFieldMapping struct {
	FieldKey string `json:"field_key"`
	Path     string `json:"path"`
	Sync     string `json:"sync"`
}

// ParseProfileFieldMappings parses a provider's mapping JSON. An empty or
// whitespace-only string means no mappings and returns nil.
func ParseProfileFieldMappings(raw string) ([]ProfileFieldMapping, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var mappings []ProfileFieldMapping
	if err := common.UnmarshalJsonStr(raw, &mappings); err != nil {
		return nil, fmt.Errorf("profile_field_mappings must be a JSON array: %w", err)
	}
	return mappings, nil
}

// validateProfileFieldMappings checks a provider's mapping JSON against the
// current profile field definitions.
func validateProfileFieldMappings(raw string) error {
	mappings, err := ParseProfileFieldMappings(raw)
	if err != nil {
		return err
	}
	seenKeys := make(map[string]struct{}, len(mappings))
	for _, mapping := range mappings {
		def, ok := setting.GetProfileFieldDefinition(mapping.FieldKey)
		if !ok {
			return fmt.Errorf("profile_field_mappings: unknown profile field %q", mapping.FieldKey)
		}
		if _, dup := seenKeys[mapping.FieldKey]; dup {
			return fmt.Errorf("profile_field_mappings: duplicate profile field %q", mapping.FieldKey)
		}
		seenKeys[mapping.FieldKey] = struct{}{}

		if strings.TrimSpace(mapping.Path) == "" {
			return fmt.Errorf("profile_field_mappings: path of %q is required", mapping.FieldKey)
		}
		if utf8.RuneCountInString(mapping.Path) > MaxProfileFieldPathLength {
			return fmt.Errorf("profile_field_mappings: path of %q must be at most %d characters", mapping.FieldKey, MaxProfileFieldPathLength)
		}
		if mapping.Sync != ProfileFieldSyncAlways && mapping.Sync != ProfileFieldSyncOnce {
			return fmt.Errorf("profile_field_mappings: sync of %q must be %q or %q", mapping.FieldKey, ProfileFieldSyncAlways, ProfileFieldSyncOnce)
		}
		if def.UserEditable && mapping.Sync == ProfileFieldSyncAlways {
			return fmt.Errorf("profile_field_mappings: user-editable field %q cannot use %q sync", mapping.FieldKey, ProfileFieldSyncAlways)
		}
	}
	return nil
}

// ValidateProfileFieldDefinitionsOption validates a ProfileFieldDefinitions
// option value before it is saved. Besides the definitions themselves, it
// rejects making a field user-editable while any provider maps it with always.
func ValidateProfileFieldDefinitionsOption(value string) error {
	defs, err := setting.ParseProfileFieldDefinitions(value)
	if err != nil {
		return err
	}
	editable := make(map[string]struct{}, len(defs))
	for _, def := range defs {
		if def.UserEditable {
			editable[def.Key] = struct{}{}
		}
	}
	if len(editable) == 0 {
		return nil
	}

	providers, err := GetAllCustomOAuthProviders()
	if err != nil {
		return err
	}
	for _, provider := range providers {
		mappings, err := ParseProfileFieldMappings(provider.ProfileFieldMappings)
		if err != nil {
			return fmt.Errorf("custom OAuth provider %q: %w", provider.Slug, err)
		}
		for _, mapping := range mappings {
			if _, ok := editable[mapping.FieldKey]; ok && mapping.Sync == ProfileFieldSyncAlways {
				return fmt.Errorf("profile field %q cannot be user-editable: custom OAuth provider %q maps it with %q sync", mapping.FieldKey, provider.Slug, ProfileFieldSyncAlways)
			}
		}
	}
	return nil
}
