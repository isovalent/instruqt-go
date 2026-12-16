// Copyright 2024 Cisco Systems, Inc. and its affiliates

// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package instruqt

import (
	"fmt"
	"time"

	graphql "github.com/hasura/go-graphql-client"
)

// TeamStatistics holds the team-wide play totals returned by teamStatistics.
//
// Instruqt counts sessions that ended within the requested period, so
// sessions still running at the end of the period are not included.
type TeamStatistics struct {
	StartedTotal   int `graphql:"started_total"`
	CompletedTotal int `graphql:"completed_total"`
	RestartedTotal int `graphql:"restarted_total"`

	// TrackStatistics is only populated with WithTrackStatistics().
	TrackStatistics []TrackStatistics `graphql:"track_statistics @include(if: $includeTrackStatistics)"`
}

// TrackStatistics holds per-track totals within TeamStatistics. Only the
// track identity and totals are selected; series, challenges and happiness
// are left out.
type TrackStatistics struct {
	Track struct {
		Id   string
		Slug string
	}
	StartedTotal   int `graphql:"started_total"`
	CompletedTotal int `graphql:"completed_total"`
	RestartedTotal int `graphql:"restarted_total"`
}

// track_statistics is opt-in: Instruqt runs extra queries for every track
// when it is selected.
//
// trackIDs is declared nullable ([String!], from a pointer) so that a nil
// value sends null, which means no track filter.
type teamStatisticsQuery struct {
	TeamStatistics TeamStatistics `graphql:"teamStatistics(teamSlug: $teamSlug, trackIDs: $trackIDs, start: $start, end: $end, filterDevelopers: $filterDevelopers)"`
}

// GetTeamStatistics retrieves team-wide started, completed and restarted
// totals between start and end in a single request, without paging.
//
// Options:
//   - WithTrackIDs: count only the given tracks.
//   - WithFilterDevelopers: leave out plays by the team's own developers.
//   - WithTrackStatistics: also return per-track totals, in the same request.
//     This is slower on Instruqt's side, so combine it with WithTrackIDs.
func (c *Client) GetTeamStatistics(start, end time.Time, opts ...Option) (TeamStatistics, error) {
	options := &options{}
	for _, opt := range opts {
		opt(options)
	}

	var trackIDs *[]graphql.String
	if len(options.trackIDs) > 0 {
		ids := make([]graphql.String, 0, len(options.trackIDs))
		for _, id := range options.trackIDs {
			ids = append(ids, graphql.String(id))
		}
		trackIDs = &ids
	}

	variables := map[string]interface{}{
		"teamSlug":         graphql.String(c.TeamSlug),
		"trackIDs":         trackIDs,
		"start":            start,
		"end":              end,
		"filterDevelopers": graphql.Boolean(options.filterDevelopers),

		"includeTrackStatistics": graphql.Boolean(options.includeTrackStatistics),
	}

	var q teamStatisticsQuery
	if err := c.GraphQLClient.Query(c.Context, &q, variables); err != nil {
		return TeamStatistics{}, fmt.Errorf("failed to retrieve team statistics: %w", err)
	}
	return q.TeamStatistics, nil
}
