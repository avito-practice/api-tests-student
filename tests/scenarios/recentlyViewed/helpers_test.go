package recentlyViewed

import (
	"encoding/json"
	"os"
	"testing"

	"api-tests-template/internal/managers/auth"
	"api-tests-template/internal/managers/catalog"
	history "api-tests-template/internal/managers/recentlyViewed"
	base "api-tests-template/tests"
	"github.com/stretchr/testify/require"
)

const (
	testLoginEnv      = "RECENTLY_VIEWED_TEST_LOGIN"
	testPasswordEnv   = "RECENTLY_VIEWED_TEST_PASSWORD"
	testAdIDEnv       = "RECENTLY_VIEWED_TEST_AD_ID"
)

// loginTestAccount использует только специально выделенный аккаунт.
func loginTestAccount(t *testing.T, loginEnv, passwordEnv string) string {
	t.Helper()
	login, password := os.Getenv(loginEnv), os.Getenv(passwordEnv)
	require.NotEmpty(t, login, "Задайте %s для выделенного аккаунта", loginEnv)
	require.NotEmpty(t, password, "Задайте %s для выделенного аккаунта", passwordEnv)
	return auth.Login(t, login, password).Token
}

// cleanHistory очищает историю до и после сценария.
func cleanHistory(t *testing.T, token string) {
	t.Helper()
	t.Cleanup(func() { history.Clear(t, token) })
	history.Clear(t, token)
}

// existingIDs выбирает существующие объявления, не изменяя их.
func existingIDs(t *testing.T, count int) []string {
	t.Helper()
	ids := catalog.IDs(t)
	if id := os.Getenv(testAdIDEnv); id != "" {
		filtered := []string{id}
		for _, candidate := range ids {
			if candidate != id {
				filtered = append(filtered, candidate)
			}
		}
		ids = filtered
	}
	require.GreaterOrEqual(t, len(ids), count, "В каталоге недостаточно существующих объявлений")
	return ids[:count]
}

// itemIDs извлекает идентификаторы объявлений из истории.
func itemIDs(t *testing.T, items []json.RawMessage) []string {
	t.Helper()
	ids := make([]string, 0, len(items))
	for _, item := range items {
		var ad struct {
			ID string `json:"id"`
		}
		require.NoError(t, json.Unmarshal(item, &ad), "Некорректное объявление в истории")
		require.NotEmpty(t, ad.ID, "У объявления в истории отсутствует ID")
		ids = append(ids, ad.ID)
	}
	return ids
}

func initialize() { base.SetupSuite() }
