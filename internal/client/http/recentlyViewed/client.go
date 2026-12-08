package recentlyViewed

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

// Get отправляет запрос истории просмотров.
func Get(t *testing.T, token string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Get(path.RecentlyViewedPath).Expect(t).End().Response
}

// Record отправляет идентификатор просмотренного объявления.
func Record(t *testing.T, token, id string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Post(path.RecentlyViewedPath).ContentType("application/json").JSON(map[string]string{"advertisement_id": id}).Expect(t).End().Response
}

// Clear отправляет запрос на очистку истории.
func Clear(t *testing.T, token string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Delete(path.RecentlyViewedPath).Expect(t).End().Response
}
