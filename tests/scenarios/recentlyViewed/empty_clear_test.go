package recentlyViewed

import (
	history "api-tests-template/internal/managers/recentlyViewed"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"testing"
)

type EmptyClearSuite struct{ suite.Suite }

func TestEmptyClearSuite(t *testing.T) { suite.Run(t, new(EmptyClearSuite)) }

func (s *EmptyClearSuite) TestClearEmptyHistory() {
	t := s.T()
	initialize()
	token := loginTestAccount(t, testLoginEnv, testPasswordEnv)
	cleanHistory(t, token)
	history.Clear(t, token)
	items, contractErr := history.List(t, token)
	require.Empty(t, items, "После повторной очистки история должна оставаться пустой")
	require.NoError(t, contractErr, "История не соответствует Swagger")
}
