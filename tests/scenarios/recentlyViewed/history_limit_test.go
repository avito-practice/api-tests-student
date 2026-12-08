package recentlyViewed

import (
	history "api-tests-template/internal/managers/recentlyViewed"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"testing"
	"time"
)

const viewInterval = time.Second

type HistoryLimitSuite struct{ suite.Suite }

func TestHistoryLimitSuite(t *testing.T) { suite.Run(t, new(HistoryLimitSuite)) }

func (s *HistoryLimitSuite) TestSixViewsKeepFiveLatest() {
	t := s.T()
	initialize()
	token := loginTestAccount(t, testLoginEnv, testPasswordEnv)
	ids := existingIDs(t, 6)
	cleanHistory(t, token)
	for i, id := range ids {
		if i > 0 {
			time.Sleep(viewInterval)
		}
		history.Record(t, token, id)
	}
	items, contractErr := history.List(t, token)
	require.Len(t, items, 5, "После шести просмотров должно остаться пять объявлений")
	require.ElementsMatch(t, ids[1:], itemIDs(t, items), "История должна содержать пять последних объявлений")
	require.NoError(t, contractErr, "История не соответствует Swagger")
}
