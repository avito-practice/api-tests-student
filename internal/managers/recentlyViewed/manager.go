package recentlyViewed

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"testing"

	client "api-tests-template/internal/client/http/recentlyViewed"
	"api-tests-template/internal/helpers/contract"
	"github.com/stretchr/testify/require"
)

// List проверяет ответ истории и возвращает объявления.
func List(t *testing.T, token string) ([]json.RawMessage, error) {
	t.Helper()
	response := client.Get(t, token)
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode, "GET /recently-viewed: неверный статус")
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	require.NoError(t, err, "GET /recently-viewed: неверный Content-Type")
	require.Equal(t, "application/json", mediaType, "GET /recently-viewed: ожидался JSON")
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err, "GET /recently-viewed: не удалось прочитать ответ")
	contractErr := contract.Validate(body, "models.RecentlyViewedListResponse")
	var result struct {
		Items json.RawMessage `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &result), "GET /recently-viewed: неверный JSON-объект")
	require.NotEmpty(t, result.Items, "GET /recently-viewed: отсутствует items")
	require.NotEqual(t, "null", string(result.Items), "GET /recently-viewed: items должен быть массивом")
	var items []json.RawMessage
	require.NoError(t, json.Unmarshal(result.Items, &items), "GET /recently-viewed: items должен быть массивом")

	return items, contractErr
}

// Record проверяет успешную запись просмотра.
func Record(t *testing.T, token, id string) {
	t.Helper()
	response := client.Record(t, token, id)
	defer response.Body.Close()
	require.Equal(t, http.StatusNoContent, response.StatusCode, "POST /recently-viewed: неверный статус")
}

// Clear проверяет успешную очистку истории.
func Clear(t *testing.T, token string) {
	t.Helper()
	response := client.Clear(t, token)
	defer response.Body.Close()
	require.Equal(t, http.StatusNoContent, response.StatusCode, "DELETE /recently-viewed: неверный статус")
}

// ExpectError проверяет статус и JSON-контракт ошибки.
func ExpectError(t *testing.T, response *http.Response, status int) {
	t.Helper()
	defer response.Body.Close()
	require.Equal(t, status, response.StatusCode, "Неожиданный статус ошибки")
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	require.NoError(t, err, "Некорректный Content-Type ошибки")
	require.Equal(t, "application/json", mediaType, "Ожидался JSON ошибки")
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err, "Не удалось прочитать ошибку")
	require.NoError(t, contract.Validate(body, "models.ErrorResponse"), "Ошибка не соответствует Swagger")
}
