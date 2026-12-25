package model

import (
	"sync"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const testProfileFieldDefinitions = `[
	{"key":"affiliation","label":"Affiliation","type":"text","user_editable":false,"show_in_list":true},
	{"key":"state","label":"State","type":"select","options":[{"value":"ATTENDING","label":"Attending"},{"value":"LEAVE","label":"Leave"}],"user_editable":false,"show_in_list":true}
]`

func setupProfileFieldTest(t *testing.T) {
	t.Helper()
	require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString(testProfileFieldDefinitions))
	require.NoError(t, DB.Exec("DELETE FROM user_profile_fields").Error)
	t.Cleanup(func() {
		require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString("[]"))
		DB.Exec("DELETE FROM user_profile_fields")
	})
}

func createProfileFieldTestUser(t *testing.T, username string) *User {
	t.Helper()
	user := &User{
		Username: username,
		AffCode:  username,
		Password: "hashed-placeholder",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Group:    "default",
	}
	require.NoError(t, DB.Create(user).Error)
	t.Cleanup(func() { _ = DB.Unscoped().Delete(&User{}, user.Id).Error })
	return user
}

func profileFieldRows(t *testing.T, userId int, key string) []UserProfileField {
	t.Helper()
	var rows []UserProfileField
	require.NoError(t, DB.Where("user_id = ? AND field_key = ?", userId, key).Find(&rows).Error)
	return rows
}

func TestSetUserProfileFieldValuesUpsert(t *testing.T) {
	setupProfileFieldTest(t)

	require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "A"}, ProfileFieldSourceOAuth))
	require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "B"}, ProfileFieldSourceAdmin))

	rows := profileFieldRows(t, 1, "affiliation")
	require.Len(t, rows, 1)
	assert.Equal(t, "B", rows[0].Value)
	assert.Equal(t, ProfileFieldSourceAdmin, rows[0].Source)
}

func TestSetUserProfileFieldValuesUnchangedSkipsWrite(t *testing.T) {
	setupProfileFieldTest(t)

	require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "A"}, ProfileFieldSourceOAuth))
	// Backdate so a rewrite would be visible even within the same second.
	require.NoError(t, DB.Model(&UserProfileField{}).Where("user_id = ?", 1).Update("updated_at", 100).Error)

	require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "A"}, ProfileFieldSourceAdmin))

	rows := profileFieldRows(t, 1, "affiliation")
	require.Len(t, rows, 1)
	assert.Equal(t, int64(100), rows[0].UpdatedAt)
	assert.Equal(t, ProfileFieldSourceOAuth, rows[0].Source)
}

func TestSetUserProfileFieldValuesEmptyDeletes(t *testing.T) {
	setupProfileFieldTest(t)

	require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "A", "state": "LEAVE"}, ProfileFieldSourceUser))
	require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": ""}, ProfileFieldSourceUser))
	// Clearing a value that was never set is a no-op.
	require.NoError(t, SetUserProfileFieldValues(2, map[string]string{"affiliation": ""}, ProfileFieldSourceUser))

	assert.Empty(t, profileFieldRows(t, 1, "affiliation"))
	assert.Len(t, profileFieldRows(t, 1, "state"), 1)
}

func TestSetUserProfileFieldValuesRejectsUnknownSource(t *testing.T) {
	setupProfileFieldTest(t)

	require.Error(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "A"}, "script"))
	assert.Empty(t, profileFieldRows(t, 1, "affiliation"))
}

func TestGetUserProfileFieldValuesHidesUndefinedKeys(t *testing.T) {
	setupProfileFieldTest(t)

	require.NoError(t, DB.Create(&UserProfileField{UserId: 1, FieldKey: "legacy", Value: "old", Source: ProfileFieldSourceAdmin}).Error)
	require.NoError(t, DB.Create(&UserProfileField{UserId: 1, FieldKey: "affiliation", Value: "A", Source: ProfileFieldSourceAdmin}).Error)

	values, err := GetUserProfileFieldValues(1)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"affiliation": "A"}, values)

	require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString(
		`[{"key":"affiliation","label":"Affiliation","type":"text"},{"key":"legacy","label":"Legacy","type":"text"}]`))
	values, err = GetUserProfileFieldValues(1)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"affiliation": "A", "legacy": "old"}, values)
}

func TestGetProfileFieldValuesByUserIds(t *testing.T) {
	setupProfileFieldTest(t)

	require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "A"}, ProfileFieldSourceAdmin))
	require.NoError(t, SetUserProfileFieldValues(2, map[string]string{"state": "LEAVE"}, ProfileFieldSourceAdmin))
	require.NoError(t, DB.Create(&UserProfileField{UserId: 3, FieldKey: "legacy", Value: "x", Source: ProfileFieldSourceAdmin}).Error)

	result, err := GetProfileFieldValuesByUserIds([]int{1, 2, 3})
	require.NoError(t, err)
	assert.Equal(t, map[int]map[string]string{
		1: {"affiliation": "A"},
		2: {"state": "LEAVE"},
	}, result)

	result, err = GetProfileFieldValuesByUserIds(nil)
	require.NoError(t, err)
	assert.Empty(t, result)
	assert.NotNil(t, result)
}

func TestSetUserProfileFieldValuesConcurrentFirstWrite(t *testing.T) {
	setupProfileFieldTest(t)

	const writers = 8
	start := make(chan struct{})
	errs := make([]error, writers)
	var wg sync.WaitGroup
	for i := range writers {
		wg.Go(func() {
			<-start
			errs[i] = SetUserProfileFieldValues(1, map[string]string{"affiliation": "A"}, ProfileFieldSourceOAuth)
		})
	}
	close(start)
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	rows := profileFieldRows(t, 1, "affiliation")
	require.Len(t, rows, 1)
	assert.Equal(t, "A", rows[0].Value)
}

// The test database has a single connection, so goroutines alone serialize and
// never reach the unique index. This simulates the race deterministically: a
// competing writer commits its row between our read and our insert.
func TestSetUserProfileFieldValuesFirstWriteLosesRace(t *testing.T) {
	setupProfileFieldTest(t)

	const callbackName = "test:profile_field_race"
	raced := false
	require.NoError(t, DB.Callback().Create().Before("gorm:create").Register(callbackName, func(tx *gorm.DB) {
		row, ok := tx.Statement.Dest.(*UserProfileField)
		if raced || !ok || row.FieldKey != "affiliation" {
			return
		}
		raced = true
		competitor := &UserProfileField{UserId: row.UserId, FieldKey: row.FieldKey, Value: "from-competitor", Source: ProfileFieldSourceOAuth, UpdatedAt: 100}
		require.NoError(t, tx.Session(&gorm.Session{NewDB: true}).Create(competitor).Error)
	}))
	t.Cleanup(func() { require.NoError(t, DB.Callback().Create().Remove(callbackName)) })

	require.NoError(t, SetUserProfileFieldValues(1, map[string]string{"affiliation": "mine", "state": "LEAVE"}, ProfileFieldSourceAdmin))

	require.True(t, raced)
	rows := profileFieldRows(t, 1, "affiliation")
	require.Len(t, rows, 1)
	assert.Equal(t, "mine", rows[0].Value)
	assert.Equal(t, ProfileFieldSourceAdmin, rows[0].Source)
	// The rest of the batch is still written in the same transaction.
	assert.Len(t, profileFieldRows(t, 1, "state"), 1)
}

func TestHardDeleteRemovesProfileFields(t *testing.T) {
	setupProfileFieldTest(t)
	user := createProfileFieldTestUser(t, "profile-field-harddelete")
	other := createProfileFieldTestUser(t, "profile-field-keeper")

	require.NoError(t, SetUserProfileFieldValues(user.Id, map[string]string{"affiliation": "A", "state": "LEAVE"}, ProfileFieldSourceAdmin))
	require.NoError(t, SetUserProfileFieldValues(other.Id, map[string]string{"affiliation": "B"}, ProfileFieldSourceAdmin))

	_, err := user.HardDelete()
	require.NoError(t, err)

	var count int64
	require.NoError(t, DB.Model(&UserProfileField{}).Where("user_id = ?", user.Id).Count(&count).Error)
	assert.Zero(t, count)
	require.NoError(t, DB.Model(&UserProfileField{}).Where("user_id = ?", other.Id).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}
