package model

import (
	"fmt"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	ProfileFieldSourceOAuth = "oauth"
	ProfileFieldSourceUser  = "user"
	ProfileFieldSourceAdmin = "admin"
)

// UserProfileField stores one admin-defined profile field value of a user.
// Values of keys that are no longer defined stay in the table but are hidden.
type UserProfileField struct {
	Id        int    `json:"id" gorm:"primaryKey"`
	UserId    int    `json:"user_id" gorm:"uniqueIndex:idx_user_profile_field,priority:1;not null"`
	FieldKey  string `json:"field_key" gorm:"type:varchar(32);uniqueIndex:idx_user_profile_field,priority:2;index;not null"`
	Value     string `json:"value" gorm:"type:varchar(255);not null"`
	Source    string `json:"source" gorm:"type:varchar(16);not null"`
	UpdatedAt int64  `json:"updated_at" gorm:"bigint"`
}

func (UserProfileField) TableName() string {
	return "user_profile_fields"
}

func definedProfileFieldKeys() map[string]struct{} {
	defs := setting.GetProfileFieldDefinitions()
	keys := make(map[string]struct{}, len(defs))
	for _, def := range defs {
		keys[def.Key] = struct{}{}
	}
	return keys
}

// GetUserProfileFieldValues returns the user's values for currently defined keys.
func GetUserProfileFieldValues(userId int) (map[string]string, error) {
	values := map[string]string{}
	defined := definedProfileFieldKeys()
	if len(defined) == 0 {
		return values, nil
	}
	var rows []UserProfileField
	if err := DB.Where("user_id = ?", userId).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		if _, ok := defined[row.FieldKey]; ok {
			values[row.FieldKey] = row.Value
		}
	}
	return values, nil
}

// GetProfileFieldValuesByUserIds returns values per user for currently defined
// keys. Users without any visible value are absent from the result.
func GetProfileFieldValuesByUserIds(userIds []int) (map[int]map[string]string, error) {
	result := map[int]map[string]string{}
	defined := definedProfileFieldKeys()
	if len(userIds) == 0 || len(defined) == 0 {
		return result, nil
	}
	var rows []UserProfileField
	if err := DB.Where("user_id IN ?", userIds).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		if _, ok := defined[row.FieldKey]; !ok {
			continue
		}
		if result[row.UserId] == nil {
			result[row.UserId] = map[string]string{}
		}
		result[row.UserId][row.FieldKey] = row.Value
	}
	return result, nil
}

// SetUserProfileFieldValues writes values for a user in one transaction.
// An empty value deletes the row; a value equal to the stored one is skipped
// (so neither value, source nor UpdatedAt change). Callers validate keys and
// values; this function only enforces the write rules.
func SetUserProfileFieldValues(userId int, values map[string]string, source string) error {
	switch source {
	case ProfileFieldSourceOAuth, ProfileFieldSourceUser, ProfileFieldSourceAdmin:
	default:
		return fmt.Errorf("invalid profile field source %q", source)
	}
	if len(values) == 0 {
		return nil
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		var rows []UserProfileField
		if err := tx.Where("user_id = ?", userId).Find(&rows).Error; err != nil {
			return err
		}
		existing := make(map[string]string, len(rows))
		for _, row := range rows {
			existing[row.FieldKey] = row.Value
		}

		now := common.GetTimestamp()
		for key, value := range values {
			current, found := existing[key]
			if value == "" {
				if !found {
					continue
				}
				if err := tx.Where("user_id = ? AND field_key = ?", userId, key).Delete(&UserProfileField{}).Error; err != nil {
					return err
				}
				continue
			}
			if found && current == value {
				continue
			}
			if found {
				if err := updateProfileFieldValue(tx, userId, key, value, source, now); err != nil {
					return err
				}
				continue
			}
			// DoNothing keeps a concurrent first write from aborting this
			// transaction (PostgreSQL) or failing the caller. If another writer
			// inserted the row first, apply ours as an update instead.
			created := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&UserProfileField{
				UserId:    userId,
				FieldKey:  key,
				Value:     value,
				Source:    source,
				UpdatedAt: now,
			})
			if created.Error != nil {
				return created.Error
			}
			if created.RowsAffected == 0 {
				if err := updateProfileFieldValue(tx, userId, key, value, source, now); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// updateProfileFieldValue is a conditional UPDATE rather than a re-read: under
// MySQL REPEATABLE READ a plain SELECT would not see a row committed after the
// transaction's snapshot, while UPDATE always sees the latest committed row.
func updateProfileFieldValue(tx *gorm.DB, userId int, key string, value string, source string, now int64) error {
	return tx.Model(&UserProfileField{}).
		Where("user_id = ? AND field_key = ? AND value <> ?", userId, key, value).
		Updates(map[string]any{"value": value, "source": source, "updated_at": now}).Error
}
