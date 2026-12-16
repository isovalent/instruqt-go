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
}

// Only top-level totals are selected. Instruqt asked us not to select
// track_statistics: it runs extra queries for every track.
type teamStatisticsQuery struct {
	TeamStatistics TeamStatistics `graphql:"teamStatistics(teamSlug: $teamSlug, start: $start, end: $end, filterDevelopers: $filterDevelopers)"`
}

// trackIDs is nullable in the schema; an empty list is not the same as no
// filter, so it is only sent when track IDs are given.
type teamStatisticsByTracksQuery struct {
	TeamStatistics TeamStatistics `graphql:"teamStatistics(teamSlug: $teamSlug, trackIDs: $trackIDs, start: $start, end: $end, filterDevelopers: $filterDevelopers)"`
}

// GetTeamStatistics retrieves team-wide started, completed and restarted
// totals between start and end in a single request, without paging.
//
// Options:
//   - WithTrackIDs: count only the given tracks.
//   - WithFilterDevelopers: leave out plays by the team's own developers.
func (c *Client) GetTeamStatistics(start, end time.Time, opts ...Option) (TeamStatistics, error) {
	options := &options{}
	for _, opt := range opts {
		opt(options)
	}

	variables := map[string]interface{}{
		"teamSlug":         graphql.String(c.TeamSlug),
		"start":            start,
		"end":              end,
		"filterDevelopers": graphql.Boolean(options.filterDevelopers),
	}

	if len(options.trackIDs) == 0 {
		var q teamStatisticsQuery
		if err := c.GraphQLClient.Query(c.Context, &q, variables); err != nil {
			return TeamStatistics{}, fmt.Errorf("failed to retrieve team statistics: %w", err)
		}
		return q.TeamStatistics, nil
	}

	trackIDs := make([]graphql.String, 0, len(options.trackIDs))
	for _, id := range options.trackIDs {
		trackIDs = append(trackIDs, graphql.String(id))
	}
	variables["trackIDs"] = trackIDs

	var q teamStatisticsByTracksQuery
	if err := c.GraphQLClient.Query(c.Context, &q, variables); err != nil {
		return TeamStatistics{}, fmt.Errorf("failed to retrieve team statistics: %w", err)
	}
	return q.TeamStatistics, nil
}
