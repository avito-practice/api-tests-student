package recentlyViewed

import (
	history "api-tests-template/internal/managers/recentlyViewed"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"testing"
)

type RecordViewSuite struct{ suite.Suite }

func TestRecordViewSuite(t *testing.T) { suite.Run(t, new(RecordViewSuite)) }

func (s *RecordViewSuite) TestRecordView() {
	t := s.T()
	initialize()
	token := loginTestAccount(t, testLoginEnv, testPasswordEnv)
	id := existingIDs(t, 1)[0]
	cleanHistory(t, token)
	history.Record(t, token, id)
	items, contractErr := history.List(t, token)
	require.Equal(t, []string{id}, itemIDs(t, items), "Записанное объявление отсутствует в истории")
	require.NoError(t, contractErr, "История не соответствует Swagger")
}
