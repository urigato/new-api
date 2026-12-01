package model

import (
	"strings"

	"github.com/QuantumNous/new-api/setting"

	"gorm.io/gorm"
)

// ProfileFieldFilter narrows a user search to users whose profile field Key
// matches Value: exactly for select and boolean fields, partially for text.
type ProfileFieldFilter struct {
	Key   string
	Value string
}

// profileFieldLikeEscaper escapes LIKE wildcards with "!" (used with
// ESCAPE '!'). A backslash is avoided because MySQL treats it as an escape
// inside string literals while PostgreSQL and SQLite do not.
var profileFieldLikeEscaper = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

// applyProfileFieldFilters adds one subquery condition per filter whose key
// is currently defined. Unknown keys and empty values are ignored, so without
// definitions the query is left unchanged.
func applyProfileFieldFilters(query *gorm.DB, filters []ProfileFieldFilter) *gorm.DB {
	for _, filter := range filters {
		if filter.Value == "" {
			continue
		}
		def, ok := setting.GetProfileFieldDefinition(filter.Key)
		if !ok {
			continue
		}
		if def.Type == setting.ProfileFieldTypeText {
			query = query.Where("id IN (SELECT user_id FROM user_profile_fields WHERE field_key = ? AND value LIKE ? ESCAPE '!')",
				filter.Key, "%"+profileFieldLikeEscaper.Replace(filter.Value)+"%")
			continue
		}
		query = query.Where("id IN (SELECT user_id FROM user_profile_fields WHERE field_key = ? AND value = ?)", filter.Key, filter.Value)
	}
	return query
}

// FillUsersProfileFields sets ProfileFields on each user from one IN query.
// Users without visible values keep a nil map; without definitions no query
// is issued.
func FillUsersProfileFields(users []*User) error {
	userIds := make([]int, 0, len(users))
	for _, user := range users {
		userIds = append(userIds, user.Id)
	}
	valuesByUser, err := GetProfileFieldValuesByUserIds(userIds)
	if err != nil {
		return err
	}
	for _, user := range users {
		user.ProfileFields = valuesByUser[user.Id]
	}
	return nil
}
