package recentlyViewed

import (
	"net/http"
	"testing"

	client "api-tests-template/internal/client/http/recentlyViewed"
	history "api-tests-template/internal/managers/recentlyViewed"
	"github.com/stretchr/testify/suite"
)

const missingAdvertisementID = "00000000-0000-0000-0000-000000000001"

type MissingAdvertisementSuite struct{ suite.Suite }

func TestMissingAdvertisementSuite(t *testing.T) { suite.Run(t, new(MissingAdvertisementSuite)) }

func (s *MissingAdvertisementSuite) TestRecordMissingAdvertisement() {
	t := s.T()
	initialize()
	token := loginTestAccount(t, testLoginEnv, testPasswordEnv)
	history.ExpectError(t, client.Record(t, token, missingAdvertisementID), http.StatusNotFound)
}
