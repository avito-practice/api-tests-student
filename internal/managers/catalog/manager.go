package catalog

import (
	client "api-tests-template/internal/client/http/catalog"
	"encoding/json"
	"github.com/stretchr/testify/require"
	"net/http"
	"testing"
)

// IDs возвращает разные ID доступных объявлений из каталога.
func IDs(t *testing.T) []string {
	t.Helper()
	response := client.List(t)
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode, "GET /advertisements: неверный статус")
	var result struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&result), "GET /advertisements: некорректный ответ")
	ids := make([]string, 0, len(result.Items))
	seen := make(map[string]bool)
	for _, item := range result.Items {
		if item.ID != "" && !seen[item.ID] {
			ids = append(ids, item.ID)
			seen[item.ID] = true
		}
	}
	return ids
}
