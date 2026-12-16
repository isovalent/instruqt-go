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
		perTrack bool
		trackIDs []graphql.String
	}{
		{
			name:  "defaults",
			query: `query ($end:Time!$filterDevelopers:Boolean!$includeTrackStatistics:Boolean!$start:Time!$teamSlug:String!$trackIDs:[String!]){teamStatistics(teamSlug: $teamSlug, trackIDs: $trackIDs, start: $start, end: $end, filterDevelopers: $filterDevelopers){started_total,completed_total,restarted_total,track_statistics @include(if: $includeTrackStatistics){track{id,slug},started_total,completed_total,restarted_total}}}`,
		},
		{
			name:     "tracks and developers filtered",
			opts:     []Option{WithTrackIDs("t1", "t2"), WithFilterDevelopers()},
			query:    `query ($end:Time!$filterDevelopers:Boolean!$includeTrackStatistics:Boolean!$start:Time!$teamSlug:String!$trackIDs:[String!]){teamStatistics(teamSlug: $teamSlug, trackIDs: $trackIDs, start: $start, end: $end, filterDevelopers: $filterDevelopers){started_total,completed_total,restarted_total,track_statistics @include(if: $includeTrackStatistics){track{id,slug},started_total,completed_total,restarted_total}}}`,
			filter:   true,
			trackIDs: []graphql.String{"t1", "t2"},
		},
		{
			name:     "track statistics",
			opts:     []Option{WithTrackIDs("t1"), WithTrackStatistics()},
			query:    `query ($end:Time!$filterDevelopers:Boolean!$includeTrackStatistics:Boolean!$start:Time!$teamSlug:String!$trackIDs:[String!]){teamStatistics(teamSlug: $teamSlug, trackIDs: $trackIDs, start: $start, end: $end, filterDevelopers: $filterDevelopers){started_total,completed_total,restarted_total,track_statistics @include(if: $includeTrackStatistics){track{id,slug},started_total,completed_total,restarted_total}}}`,
			perTrack: true,
			trackIDs: []graphql.String{"t1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockGraphQLClient)
			client := &Client{GraphQLClient: mockClient, TeamSlug: "isovalent"}
			var req GraphQLRequest
			mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
				req = captureGraphQLRequest(t, args)
				q := args.Get(1).(*teamStatisticsQuery)
				q.TeamStatistics = TeamStatistics{StartedTotal: 10, CompletedTotal: 4, RestartedTotal: 1}
			}).Return(nil)

			stats, err := client.GetTeamStatistics(start, end, tt.opts...)
			require.NoError(t, err)
			assert.Equal(t, TeamStatistics{StartedTotal: 10, CompletedTotal: 4, RestartedTotal: 1}, stats)
			assert.Equal(t, tt.query, req.Query)
			assert.Equal(t, graphql.Boolean(tt.perTrack), req.Variables["includeTrackStatistics"])
			assert.Equal(t, graphql.String("isovalent"), req.Variables["teamSlug"])
			assert.Equal(t, start, req.Variables["start"])
			assert.Equal(t, end, req.Variables["end"])
			assert.Equal(t, graphql.Boolean(tt.filter), req.Variables["filterDevelopers"])
			trackIDs := req.Variables["trackIDs"].(*[]graphql.String)
			if tt.trackIDs == nil {
				assert.Nil(t, trackIDs, "no track filter must be sent as null")
			} else {
				require.NotNil(t, trackIDs)
				assert.Equal(t, tt.trackIDs, *trackIDs)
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
