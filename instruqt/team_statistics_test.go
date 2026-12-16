package instruqt

import (
	"errors"
	"testing"
	"time"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetTeamStatistics(t *testing.T) {
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		opts     []Option
		query    string
		filter   bool
		trackIDs []graphql.String
	}{
		{
			name:  "defaults",
			query: `query ($end:Time!$filterDevelopers:Boolean!$start:Time!$teamSlug:String!){teamStatistics(teamSlug: $teamSlug, start: $start, end: $end, filterDevelopers: $filterDevelopers){started_total,completed_total,restarted_total}}`,
		},
		{
			name:     "tracks and developers filtered",
			opts:     []Option{WithTrackIDs("t1", "t2"), WithFilterDevelopers()},
			query:    `query ($end:Time!$filterDevelopers:Boolean!$start:Time!$teamSlug:String!$trackIDs:[String!]!){teamStatistics(teamSlug: $teamSlug, trackIDs: $trackIDs, start: $start, end: $end, filterDevelopers: $filterDevelopers){started_total,completed_total,restarted_total}}`,
			filter:   true,
			trackIDs: []graphql.String{"t1", "t2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockGraphQLClient)
			client := &Client{GraphQLClient: mockClient, TeamSlug: "isovalent"}
			var req GraphQLRequest
			mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
				req = captureGraphQLRequest(t, args)
				switch q := args.Get(1).(type) {
				case *teamStatisticsQuery:
					q.TeamStatistics = TeamStatistics{StartedTotal: 10, CompletedTotal: 4, RestartedTotal: 1}
				case *teamStatisticsByTracksQuery:
					q.TeamStatistics = TeamStatistics{StartedTotal: 10, CompletedTotal: 4, RestartedTotal: 1}
				}
			}).Return(nil)

			stats, err := client.GetTeamStatistics(start, end, tt.opts...)
			require.NoError(t, err)
			assert.Equal(t, TeamStatistics{StartedTotal: 10, CompletedTotal: 4, RestartedTotal: 1}, stats)
			assert.Equal(t, tt.query, req.Query)
			assert.NotContains(t, req.Query, "track_statistics")
			assert.Equal(t, graphql.String("isovalent"), req.Variables["teamSlug"])
			assert.Equal(t, start, req.Variables["start"])
			assert.Equal(t, end, req.Variables["end"])
			assert.Equal(t, graphql.Boolean(tt.filter), req.Variables["filterDevelopers"])
			if tt.trackIDs == nil {
				assert.NotContains(t, req.Variables, "trackIDs")
			} else {
				assert.Equal(t, tt.trackIDs, req.Variables["trackIDs"])
			}
		})
	}
}

func TestGetTeamStatisticsError(t *testing.T) {
	mockClient := new(MockGraphQLClient)
	client := &Client{GraphQLClient: mockClient}
	mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Return(errors.New("boom"))

	_, err := client.GetTeamStatistics(time.Now(), time.Now())
	assert.ErrorContains(t, err, "boom")
}
