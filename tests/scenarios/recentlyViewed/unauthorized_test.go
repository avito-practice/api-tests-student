package recentlyViewed

import (
	client "api-tests-template/internal/client/http/recentlyViewed"
	history "api-tests-template/internal/managers/recentlyViewed"
	"github.com/stretchr/testify/suite"
	"net/http"
	"testing"
)

type UnauthorizedSuite struct{ suite.Suite }

func TestUnauthorizedSuite(t *testing.T) { suite.Run(t, new(UnauthorizedSuite)) }

func (s *UnauthorizedSuite) TestHistoryWithoutToken() {
	initialize()
	s.Run("read", func() { history.ExpectError(s.T(), client.Get(s.T(), ""), http.StatusUnauthorized) })
	s.Run("record", func() {
		history.ExpectError(s.T(), client.Record(s.T(), "", "00000000-0000-0000-0000-000000000001"), http.StatusUnauthorized)
	})
	s.Run("clear", func() { history.ExpectError(s.T(), client.Clear(s.T(), ""), http.StatusUnauthorized) })
}
