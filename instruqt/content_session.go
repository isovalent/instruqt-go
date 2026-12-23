// Copyright 2026 Cisco Systems, Inc. and its affiliates
//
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

// ContentType identifies the kind of content a session belongs to.
type ContentType string

const (
	ContentTypeTrack ContentType = "TRACK"
	ContentTypeLab   ContentType = "LAB"
)

// ContentFilter narrows a content report to specific IDs of one content type.
type ContentFilter struct {
	ContentType ContentType `json:"contentType"`
	IDs         []string    `json:"ids"`
}

// ContentReportFilter limits the sessions returned by GetContentSessions.
// A session must match every field that is set.
type ContentReportFilter struct {
	ContentTypes           []ContentType           `json:"contentTypes,omitempty"`
	Content                []ContentFilter         `json:"content,omitempty"`
	ContentSlugs           []string                `json:"contentSlugs,omitempty"`
	InviteIDs              []string                `json:"inviteIds,omitempty"`
	LandingPageIDs         []string                `json:"landingPageIds,omitempty"`
	Tags                   []string                `json:"tags,omitempty"`
	UserIDs                []string                `json:"userIds,omitempty"`
	PlayType               *PlayType               `json:"playType,omitempty"`
	CustomParameterFilters []CustomParameterFilter `json:"customParameterFilters,omitempty"`
}

// ContentSessionOrderField identifies a field used to order content sessions.
type ContentSessionOrderField string

const (
	ContentSessionOrderByStartedAt     ContentSessionOrderField = "STARTED_AT"
	ContentSessionOrderByProgress      ContentSessionOrderField = "PROGRESS"
	ContentSessionOrderByTimeSpent     ContentSessionOrderField = "TIME_SPENT"
	ContentSessionOrderByPauseDuration ContentSessionOrderField = "PAUSE_DURATION"
)

// ContentSessionOrder is the sort order used by GetContentSessions.
type ContentSessionOrder struct {
	Field     ContentSessionOrderField `json:"field"`
	Direction Direction                `json:"direction,omitempty"`
}

// ContentReportUser contains the basic identity fields returned in reports.
type ContentReportUser struct {
	Id          string `graphql:"id"`
	Email       string
	FirstName   string
	LastName    string
	DisplayName string
}

// ContentReportCustomParameter is a key/value pair attached to a session.
type ContentReportCustomParameter struct {
	Key   string
	Value string
}

// ContentSession is one completed run of a track or lab.
type ContentSession struct {
	Id                   string `graphql:"id"`
	ContentType          ContentType
	ContentId            string `graphql:"contentId"`
	ContentName          string
	ContentSlug          string
	User                 *ContentReportUser
	CustomParameters     []ContentReportCustomParameter
	Progress             *float64
	CompletedChallenges  int
	TotalChallenges      int
	TimeSpentSeconds     int
	PauseDurationSeconds *int
	StartedAt            *time.Time
	StoppedAt            *time.Time
	Mode                 string
	StoppedReason        string
	IsDeveloperSession   bool
	Referrer             string
	ReviewScore          *int
}

// ContentSessionPage is a paginated set of content sessions.
type ContentSessionPage struct {
	Items      []ContentSession
	TotalItems int
}

type contentSessionsQuery struct {
	ContentSessions ContentSessionPage `graphql:"contentSessions(teamSlug: $teamSlug, dateRange: {from: $from, to: $to}, filter: $filter, pagination: {skip: $skip, take: $take}, orderBy: $orderBy)"`
}

type contentSessionQuery struct {
	ContentSession *ContentSession `graphql:"contentSession(teamSlug: $teamSlug, contentType: $contentType, id: $id, stoppedAt: $stoppedAt)"`
}

// GetContentSessions retrieves a page of completed track and lab sessions.
// The requested page size must be between 1 and 100, as required by Instruqt.
// Pass nil for filter or order when the corresponding defaults are wanted.
func (c *Client) GetContentSessions(from, to time.Time, take, skip int, filter *ContentReportFilter, order *ContentSessionOrder) ([]ContentSession, int, error) {
	if take < 1 || take > 100 {
		return nil, 0, fmt.Errorf("content session page size must be between 1 and 100: %d", take)
	}
	if skip < 0 {
		return nil, 0, fmt.Errorf("content session offset must not be negative: %d", skip)
	}

	variables := map[string]interface{}{
		"teamSlug": graphql.String(c.TeamSlug),
		"from":     from,
		"to":       to,
		"filter":   filter,
		"skip":     graphql.Int(skip),
		"take":     graphql.Int(take),
		"orderBy":  order,
	}

	var q contentSessionsQuery
	if err := c.GraphQLClient.Query(c.Context, &q, variables); err != nil {
		return nil, 0, fmt.Errorf("content sessions GraphQL query failed: %w", err)
	}
	return q.ContentSessions.Items, q.ContentSessions.TotalItems, nil
}

// GetContentSession retrieves one track or lab session by its ID. Pass
// stoppedAt when available for track sessions to let Instruqt find it faster.
func (c *Client) GetContentSession(id string, contentType ContentType, stoppedAt *time.Time) (*ContentSession, error) {
	if id == "" {
		return nil, fmt.Errorf("content session ID must not be empty")
	}
	if contentType != ContentTypeTrack && contentType != ContentTypeLab {
		return nil, fmt.Errorf("unsupported content session type %q", contentType)
	}

	variables := map[string]interface{}{
		"teamSlug":    graphql.String(c.TeamSlug),
		"contentType": contentType,
		"id":          graphql.ID(id),
		"stoppedAt":   stoppedAt,
	}

	var q contentSessionQuery
	if err := c.GraphQLClient.Query(c.Context, &q, variables); err != nil {
		return nil, fmt.Errorf("content session GraphQL query failed: %w", err)
	}
	return q.ContentSession, nil
}
