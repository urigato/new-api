package model

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"

	"github.com/tidwall/gjson"
)

// ProfileFieldSyncValue is one value extracted from a provider's userinfo.
type ProfileFieldSyncValue struct {
	FieldKey string
	Value    string
	Sync     string
}

// ExtractProfileFieldSyncValues reads the mapped userinfo values. Mappings whose
// field is no longer defined, and values that are missing, null, empty, arrays,
// objects or not convertible to the field type, are skipped. Values longer than
// the limit are cut on a rune boundary. An empty or non-JSON body yields nothing.
func ExtractProfileFieldSyncValues(defs []setting.ProfileFieldDefinition, mappings []ProfileFieldMapping, rawUserInfo string) []ProfileFieldSyncValue {
	if len(mappings) == 0 || !gjson.Valid(rawUserInfo) {
		return nil
	}
	defsByKey := make(map[string]setting.ProfileFieldDefinition, len(defs))
	for _, def := range defs {
		defsByKey[def.Key] = def
	}

	var values []ProfileFieldSyncValue
	for _, mapping := range mappings {
		def, ok := defsByKey[mapping.FieldKey]
		if !ok {
			continue
		}
		result := gjson.Get(rawUserInfo, mapping.Path)
		if !result.Exists() || result.Type == gjson.Null {
			continue
		}
		if result.IsArray() || result.IsObject() {
			common.SysLog(fmt.Sprintf("profile field sync skipped: field=%s path=%s is not a scalar", mapping.FieldKey, mapping.Path))
			continue
		}
		value := strings.TrimSpace(strings.ToValidUTF8(result.String(), ""))
		if value == "" {
			continue
		}
		if def.Type == setting.ProfileFieldTypeBoolean {
			switch strings.ToLower(value) {
			case "true", "1":
				value = "true"
			case "false", "0":
				value = "false"
			default:
				continue
			}
		}
		if utf8.RuneCountInString(value) > setting.MaxProfileFieldValueLength {
			value = string([]rune(value)[:setting.MaxProfileFieldValueLength])
		}
		values = append(values, ProfileFieldSyncValue{FieldKey: mapping.FieldKey, Value: value, Sync: mapping.Sync})
	}
	return values
}

// SyncUserProfileFieldsFromOAuth writes the userinfo values mapped by a provider.
// "always" mappings overwrite; "once" mappings only fill values that are absent.
// Broken mapping JSON returns an error without writing anything.
func SyncUserProfileFieldsFromOAuth(userId int, mappingsJSON string, rawUserInfo string) error {
	mappings, err := ParseProfileFieldMappings(mappingsJSON)
	if err != nil {
		return err
	}
	extracted := ExtractProfileFieldSyncValues(setting.GetProfileFieldDefinitions(), mappings, rawUserInfo)
	if len(extracted) == 0 {
		return nil
	}

	existing, err := GetUserProfileFieldValues(userId)
	if err != nil {
		return err
	}
	toWrite := make(map[string]string, len(extracted))
	for _, item := range extracted {
		if item.Sync == ProfileFieldSyncOnce {
			if _, has := existing[item.FieldKey]; has {
				continue
			}
		}
		toWrite[item.FieldKey] = item.Value
	}
	return SetUserProfileFieldValues(userId, toWrite, ProfileFieldSourceOAuth)
}
