package catalog

import (
	apiRunner "api-tests-template/internal/helpers/api-runner"
	"net/http"
	"testing"
)

// List запрашивает доступные объявления каталога.
func List(t *testing.T) *http.Response {
	return apiRunner.GetRunner().Create().Get("/advertisements").Query("limit", "50").Expect(t).End().Response
}
