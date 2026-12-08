package recentlyViewed

import (
	client "api-tests-template/internal/client/http/recentlyViewed"
	history "api-tests-template/internal/managers/recentlyViewed"
	"github.com/stretchr/testify/suite"
	"net/http"
	"testing"
)

const invalidID = "not-a-uuid"

type InvalidViewSuite struct{ suite.Suite }

func TestInvalidViewSuite(t *testing.T) { suite.Run(t, new(InvalidViewSuite)) }

func (s *InvalidViewSuite) TestInvalidID() {
	t := s.T()
	initialize()
	token := loginTestAccount(t, testLoginEnv, testPasswordEnv)
	history.ExpectError(t, client.Record(t, token, invalidID), http.StatusBadRequest)
}
