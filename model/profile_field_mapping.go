package model

import "github.com/QuantumNous/new-api/setting"

// ValidateProfileFieldDefinitionsOption validates a ProfileFieldDefinitions
// option value before it is saved.
func ValidateProfileFieldDefinitionsOption(value string) error {
	_, err := setting.ParseProfileFieldDefinitions(value)
	return err
}
