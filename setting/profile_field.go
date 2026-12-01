package setting

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
)

const ProfileFieldDefinitionsOptionKey = "ProfileFieldDefinitions"

const (
	ProfileFieldTypeText    = "text"
	ProfileFieldTypeBoolean = "boolean"
	ProfileFieldTypeSelect  = "select"
)

const (
	MaxProfileFieldDefinitions = 20
	MaxProfileFieldOptions     = 50
	MaxProfileFieldLabelLength = 64
	MaxProfileFieldValueLength = 255
)

var profileFieldKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

type ProfileFieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type ProfileFieldDefinition struct {
	Key          string               `json:"key"`
	Label        string               `json:"label"`
	Type         string               `json:"type"`
	Options      []ProfileFieldOption `json:"options,omitempty"`
	UserEditable bool                 `json:"user_editable"`
	ShowInList   bool                 `json:"show_in_list"`
}

var profileFieldDefinitions atomic.Pointer[[]ProfileFieldDefinition]

func init() {
	empty := []ProfileFieldDefinition{}
	profileFieldDefinitions.Store(&empty)
}

func cloneProfileFieldDefinitions(defs []ProfileFieldDefinition) []ProfileFieldDefinition {
	cloned := make([]ProfileFieldDefinition, len(defs))
	for i, def := range defs {
		cloned[i] = def
		if def.Options != nil {
			cloned[i].Options = append([]ProfileFieldOption(nil), def.Options...)
		}
	}
	return cloned
}

// ParseProfileFieldDefinitions parses and validates a definitions JSON array.
// An empty (or whitespace-only) string means no definitions.
func ParseProfileFieldDefinitions(jsonString string) ([]ProfileFieldDefinition, error) {
	defs := []ProfileFieldDefinition{}
	if strings.TrimSpace(jsonString) == "" {
		return defs, nil
	}
	if err := common.UnmarshalJsonStr(jsonString, &defs); err != nil {
		return nil, fmt.Errorf("profile field definitions must be a JSON array: %w", err)
	}
	if defs == nil {
		defs = []ProfileFieldDefinition{}
	}
	if len(defs) > MaxProfileFieldDefinitions {
		return nil, fmt.Errorf("at most %d profile fields are allowed", MaxProfileFieldDefinitions)
	}

	seenKeys := make(map[string]struct{}, len(defs))
	for _, def := range defs {
		if !profileFieldKeyPattern.MatchString(def.Key) {
			return nil, fmt.Errorf("invalid profile field key %q: must match %s", def.Key, profileFieldKeyPattern.String())
		}
		if _, dup := seenKeys[def.Key]; dup {
			return nil, fmt.Errorf("duplicate profile field key %q", def.Key)
		}
		seenKeys[def.Key] = struct{}{}

		labelLength := utf8.RuneCountInString(strings.TrimSpace(def.Label))
		if labelLength == 0 || utf8.RuneCountInString(def.Label) > MaxProfileFieldLabelLength {
			return nil, fmt.Errorf("profile field %q: label must be 1 to %d characters", def.Key, MaxProfileFieldLabelLength)
		}

		switch def.Type {
		case ProfileFieldTypeText, ProfileFieldTypeBoolean:
			if len(def.Options) > 0 {
				return nil, fmt.Errorf("profile field %q: options are only allowed for select fields", def.Key)
			}
		case ProfileFieldTypeSelect:
			if err := validateProfileFieldOptions(def); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("profile field %q: unsupported type %q", def.Key, def.Type)
		}
	}
	return defs, nil
}

func validateProfileFieldOptions(def ProfileFieldDefinition) error {
	if len(def.Options) == 0 || len(def.Options) > MaxProfileFieldOptions {
		return fmt.Errorf("profile field %q: select fields need 1 to %d options", def.Key, MaxProfileFieldOptions)
	}
	seenValues := make(map[string]struct{}, len(def.Options))
	for _, option := range def.Options {
		if option.Value == "" || utf8.RuneCountInString(option.Value) > MaxProfileFieldValueLength {
			return fmt.Errorf("profile field %q: option value must be 1 to %d characters", def.Key, MaxProfileFieldValueLength)
		}
		// NormalizeProfileFieldInput trims input before comparing, so a value
		// with surrounding whitespace could never be selected.
		if option.Value != strings.TrimSpace(option.Value) {
			return fmt.Errorf("profile field %q: option value must not have leading or trailing whitespace", def.Key)
		}
		if _, dup := seenValues[option.Value]; dup {
			return fmt.Errorf("profile field %q: duplicate option value %q", def.Key, option.Value)
		}
		seenValues[option.Value] = struct{}{}
		if utf8.RuneCountInString(strings.TrimSpace(option.Label)) == 0 || utf8.RuneCountInString(option.Label) > MaxProfileFieldLabelLength {
			return fmt.Errorf("profile field %q: option label must be 1 to %d characters", def.Key, MaxProfileFieldLabelLength)
		}
	}
	return nil
}

// UpdateProfileFieldDefinitionsByJsonString replaces the in-memory definitions.
// On a validation error the previous definitions stay in place.
func UpdateProfileFieldDefinitionsByJsonString(jsonString string) error {
	defs, err := ParseProfileFieldDefinitions(jsonString)
	if err != nil {
		return err
	}
	profileFieldDefinitions.Store(&defs)
	return nil
}

func ProfileFieldDefinitions2JsonString() string {
	jsonBytes, err := common.Marshal(GetProfileFieldDefinitions())
	if err != nil {
		return "[]"
	}
	return string(jsonBytes)
}

// GetProfileFieldDefinitions returns a deep copy of the current definitions.
func GetProfileFieldDefinitions() []ProfileFieldDefinition {
	return cloneProfileFieldDefinitions(*profileFieldDefinitions.Load())
}

func GetProfileFieldDefinition(key string) (ProfileFieldDefinition, bool) {
	for _, def := range *profileFieldDefinitions.Load() {
		if def.Key == key {
			return cloneProfileFieldDefinitions([]ProfileFieldDefinition{def})[0], true
		}
	}
	return ProfileFieldDefinition{}, false
}

// NormalizeProfileFieldInput validates a human-entered value against def and
// returns its stored form. An empty value is always valid and means "clear".
func NormalizeProfileFieldInput(def ProfileFieldDefinition, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if utf8.RuneCountInString(value) > MaxProfileFieldValueLength {
		return "", fmt.Errorf("value of %q must be at most %d characters", def.Key, MaxProfileFieldValueLength)
	}
	switch def.Type {
	case ProfileFieldTypeText:
		return value, nil
	case ProfileFieldTypeBoolean:
		if value != "true" && value != "false" {
			return "", fmt.Errorf("value of %q must be true or false", def.Key)
		}
		return value, nil
	case ProfileFieldTypeSelect:
		for _, option := range def.Options {
			if option.Value == value {
				return value, nil
			}
		}
		return "", fmt.Errorf("value of %q is not one of the defined options", def.Key)
	}
	return "", errors.New("unsupported profile field type")
}
