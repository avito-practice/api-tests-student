package recentlyViewed

import (
	"testing"

	history "api-tests-template/internal/managers/recentlyViewed"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type ClearHistorySuite struct{ suite.Suite }

func TestClearHistorySuite(t *testing.T) { suite.Run(t, new(ClearHistorySuite)) }

// TestClearHistory проверяет запись просмотра и очистку отдельным чтением.
func (s *ClearHistorySuite) TestClearHistory() {
	t := s.T()
	initialize()
	token := loginTestAccount(t, testLoginEnv, testPasswordEnv)
	id := existingIDs(t, 1)[0]
	cleanHistory(t, token)
	history.Record(t, token, id)
	items, beforeContractErr := history.List(t, token)
	require.Len(t, items, 1, "После записи история должна содержать одно объявление")
	require.Equal(t, id, itemIDs(t, items)[0], "История содержит другое объявление")
	history.Clear(t, token)
	emptyItems, afterContractErr := history.List(t, token)
	require.Empty(t, emptyItems, "После очистки история должна быть пустой")
	require.NoError(t, beforeContractErr, "GET /recently-viewed до очистки: ответ не соответствует Swagger")
	require.NoError(t, afterContractErr, "GET /recently-viewed после очистки: ответ не соответствует Swagger")
}
