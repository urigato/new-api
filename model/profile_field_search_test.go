package model

import (
	"testing"

	"github.com/QuantumNous/new-api/setting"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const searchProfileFieldDefinitions = `[
	{"key":"affiliation","label":"Affiliation","type":"text","user_editable":false,"show_in_list":true},
	{"key":"state","label":"State","type":"select","options":[{"value":"ATTENDING","label":"Attending"},{"value":"LEAVE","label":"Leave"}],"user_editable":false,"show_in_list":true},
	{"key":"is_faculty","label":"Faculty","type":"boolean","user_editable":false,"show_in_list":true}
]`

type profileFieldSearchFixture struct {
	u1, u2, u3 *User
}

// setupProfileFieldSearchTest creates u1 and u2 with values and u3 without.
// Every username starts with "pfsearch" so searches can scope to them.
func setupProfileFieldSearchTest(t *testing.T) profileFieldSearchFixture {
	t.Helper()
	setupProfileFieldTest(t)
	require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString(searchProfileFieldDefinitions))
	fixture := profileFieldSearchFixture{
		u1: createProfileFieldTestUser(t, "pfsearch1"),
		u2: createProfileFieldTestUser(t, "pfsearch2"),
		u3: createProfileFieldTestUser(t, "pfsearch3"),
	}
	require.NoError(t, SetUserProfileFieldValues(fixture.u1.Id, map[string]string{
		"affiliation": "소프트웨어학부", "state": "ATTENDING", "is_faculty": "false",
	}, ProfileFieldSourceOAuth))
	require.NoError(t, SetUserProfileFieldValues(fixture.u2.Id, map[string]string{
		"affiliation": "인공지능학부", "state": "LEAVE",
	}, ProfileFieldSourceOAuth))
	return fixture
}

func searchProfileFieldUsers(t *testing.T, filters ...ProfileFieldFilter) ([]int, int64) {
	t.Helper()
	users, total, err := SearchUsers("pfsearch", "", nil, nil, filters, 0, 20, NewUserSortOptions("id", "asc"))
	require.NoError(t, err)
	return collectUserIDs(users), total
}

func TestSearchUsersProfileFilterExact(t *testing.T) {
	f := setupProfileFieldSearchTest(t)

	ids, total := searchProfileFieldUsers(t, ProfileFieldFilter{Key: "state", Value: "ATTENDING"})
	assert.Equal(t, []int{f.u1.Id}, ids)
	assert.EqualValues(t, 1, total)

	ids, total = searchProfileFieldUsers(t, ProfileFieldFilter{Key: "state", Value: "ATTEND"})
	assert.Empty(t, ids, "select fields must not match partially")
	assert.Zero(t, total)
}

func TestSearchUsersProfileFilterBoolean(t *testing.T) {
	f := setupProfileFieldSearchTest(t)

	ids, _ := searchProfileFieldUsers(t, ProfileFieldFilter{Key: "is_faculty", Value: "false"})
	assert.Equal(t, []int{f.u1.Id}, ids)
}

func TestSearchUsersProfileFilterTextPartial(t *testing.T) {
	f := setupProfileFieldSearchTest(t)

	ids, _ := searchProfileFieldUsers(t, ProfileFieldFilter{Key: "affiliation", Value: "학부"})
	assert.Equal(t, []int{f.u1.Id, f.u2.Id}, ids)

	ids, _ = searchProfileFieldUsers(t, ProfileFieldFilter{Key: "affiliation", Value: "소프트"})
	assert.Equal(t, []int{f.u1.Id}, ids)
}

func TestSearchUsersProfileFilterMultiple(t *testing.T) {
	setupProfileFieldSearchTest(t)

	ids, total := searchProfileFieldUsers(t,
		ProfileFieldFilter{Key: "state", Value: "ATTENDING"},
		ProfileFieldFilter{Key: "affiliation", Value: "인공지능"},
	)
	assert.Empty(t, ids)
	assert.Zero(t, total)
}

func TestSearchUsersProfileFilterUnknownKeyIgnored(t *testing.T) {
	f := setupProfileFieldSearchTest(t)

	ids, total := searchProfileFieldUsers(t, ProfileFieldFilter{Key: "ghost", Value: "x"})
	assert.Equal(t, []int{f.u1.Id, f.u2.Id, f.u3.Id}, ids)
	assert.EqualValues(t, 3, total)
}

func TestSearchUsersProfileFilterSpecialCharacters(t *testing.T) {
	setupProfileFieldSearchTest(t)

	// "%", "_" and "!" alone would match every value if they reached LIKE
	// unescaped, so they must also come back empty.
	for _, value := range []string{"O'Brien", "100%", "a_b", "%", "_", "!", "!%"} {
		for _, key := range []string{"affiliation", "state"} {
			ids, total := searchProfileFieldUsers(t, ProfileFieldFilter{Key: key, Value: value})
			assert.Empty(t, ids, "%s=%s", key, value)
			assert.Zero(t, total, "%s=%s", key, value)
		}
	}
}

func TestSearchUsersProfileFilterCountsTotal(t *testing.T) {
	f := setupProfileFieldSearchTest(t)

	users, total, err := SearchUsers("pfsearch", "", nil, nil, []ProfileFieldFilter{{Key: "affiliation", Value: "학부"}}, 0, 1, NewUserSortOptions("id", "asc"))
	require.NoError(t, err)
	assert.Equal(t, []int{f.u1.Id}, collectUserIDs(users))
	assert.EqualValues(t, 2, total)
}

func TestFillUsersProfileFields(t *testing.T) {
	f := setupProfileFieldSearchTest(t)
	users := []*User{{Id: f.u1.Id}, {Id: f.u2.Id}, {Id: f.u3.Id}}

	require.NoError(t, FillUsersProfileFields(users))
	assert.Equal(t, map[string]string{"affiliation": "소프트웨어학부", "state": "ATTENDING", "is_faculty": "false"}, users[0].ProfileFields)
	assert.Equal(t, map[string]string{"affiliation": "인공지능학부", "state": "LEAVE"}, users[1].ProfileFields)
	assert.Nil(t, users[2].ProfileFields)

	t.Run("no definitions issues no query", func(t *testing.T) {
		require.NoError(t, setting.UpdateProfileFieldDefinitionsByJsonString("[]"))
		closedDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
		require.NoError(t, err)
		sqlDB, err := closedDB.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
		previousDB := DB
		DB = closedDB
		t.Cleanup(func() { DB = previousDB })

		users := []*User{{Id: f.u1.Id}, {Id: f.u2.Id}, {Id: f.u3.Id}}
		require.NoError(t, FillUsersProfileFields(users), "a query against the closed DB would fail")
		for _, user := range users {
			assert.Nil(t, user.ProfileFields)
		}
	})
}
