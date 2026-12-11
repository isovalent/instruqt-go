// Copyright 2024 Cisco Systems, Inc. and its affiliates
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
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type playUserTransport func(*http.Request) (*http.Response, error)

func (f playUserTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetPlaysUserIsOptIn(t *testing.T) {
	for _, tc := range []struct {
		name        string
		opts        []Option
		wantUser    bool
		wantUserIDs string
	}{
		{name: "default"},
		{name: "user filter only", opts: []Option{WithUserIDs("user-1")}, wantUserIDs: `["user-1"]`},
		{name: "with user", opts: []Option{WithUser()}, wantUser: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := playUserTransport(func(r *http.Request) (*http.Response, error) {
				var request struct {
					Query     string                     `json:"query"`
					Variables map[string]json.RawMessage `json:"variables"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(request.Query, "user @include(if: $includeUser)") {
					t.Fatal("GetPlays query does not conditionally select user")
				}
				if string(request.Variables["includeUser"]) != map[bool]string{false: "false", true: "true"}[tc.wantUser] {
					t.Fatalf("includeUser=%s, want %v", request.Variables["includeUser"], tc.wantUser)
				}
				if tc.wantUserIDs != "" && string(request.Variables["userIds"]) != tc.wantUserIDs {
					t.Fatalf("userIds=%s, want %s", request.Variables["userIds"], tc.wantUserIDs)
				}
				body := `{"data":{"playReports":{"items":[{"id":"play-1"}],"totalItems":1}}}`
				if tc.wantUser {
					body = `{"data":{"playReports":{"items":[{"id":"play-1","user":{"id":"user-1"}}],"totalItems":1}}}`
				}
				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			client := &Client{Context: context.Background(), TeamSlug: "isovalent", GraphQLClient: graphql.NewClient("https://instruqt.invalid/graphql", &http.Client{Transport: transport})}
			plays, total, err := client.GetPlays(time.Time{}, time.Time{}, 10, 0, tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			if len(plays) != 1 || total != 1 || (plays[0].User.Id != "") != tc.wantUser {
				t.Fatalf("plays=%+v total=%d, wantUser=%v", plays, total, tc.wantUser)
			}
		})
	}
}

func TestGetPlayReportItemStillIncludesUser(t *testing.T) {
	transport := playUserTransport(func(r *http.Request) (*http.Response, error) {
		var request struct {
			Query     string                     `json:"query"`
			Variables map[string]json.RawMessage `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(request.Query, "user @include(if: $includeUser)") || string(request.Variables["includeUser"]) != "true" {
			t.Fatal("GetPlayReportItem must continue to include user")
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"data":{"playReportItem":{"id":"play-1","user":{"id":"user-1"}}}}`))}, nil
	})
	client := &Client{Context: context.Background(), TeamSlug: "isovalent", GraphQLClient: graphql.NewClient("https://instruqt.invalid/graphql", &http.Client{Transport: transport})}
	play, err := client.GetPlayReportItem("play-1")
	if err != nil {
		t.Fatal(err)
	}
	if play.User.Id != "user-1" {
		t.Fatalf("user ID=%q", play.User.Id)
	}
}

// TestGetPlays_WithFilters tests the GetPlays function with specific filters applied.
func TestGetPlays_WithFilters(t *testing.T) {
	mockClient := new(MockGraphQLClient)
	client := &Client{
		GraphQLClient: mockClient,
		TeamSlug:      "isovalent",
		Context:       context.Background(),
	}

	mockResponse := playQuery{
		PlayReports: PlayReports{
			Items:      []PlayReport{{Id: "play-2"}},
			TotalItems: 1,
		},
	}

	// Mock the Query method for the GraphQL client
	mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		vars := args.Get(2).(map[string]interface{})

		q := args.Get(1).(*playQuery)
		*q = mockResponse

		// Check that the play type and filters are set correctly
		assert.Equal(t, PlayTypeDeveloper, vars["playType"], "Expected playType to be PlayTypeDeveloper")
		assert.Equal(t, []graphql.String{graphql.String("track-1")}, vars["trackIds"], "Expected trackIds to contain 'track-1'")
	}).Return(nil).Once()

	// Define filters using Functional Options
	options := []Option{
		WithTrackIDs("track-1"),
		WithPlayType(PlayTypeDeveloper),
	}

	// Execute GetPlays with filters
	from := time.Now().AddDate(0, 0, -30) // 30 days ago
	to := time.Now()
	take := 10
	skip := 0
	plays, totalItems, err := client.GetPlays(from, to, take, skip, options...)

	// Assert the results
	assert.NoError(t, err, "Expected no error from GetPlays")
	assert.Equal(t, 1, totalItems, "Expected TotalItems to be 1")
	assert.Equal(t, "play-2", plays[0].Id, "Expected Play ID to be 'play-2'")

	// Ensure the mock expectations are met
	mockClient.AssertExpectations(t)
}

// TestGetPlays_WithPartialFilters tests the GetPlays function with partial filters applied.
func TestGetPlays_WithPartialFilters(t *testing.T) {
	mockClient := new(MockGraphQLClient)
	client := &Client{
		GraphQLClient: mockClient,
		TeamSlug:      "isovalent",
		Context:       context.Background(),
	}

	mockResponse := playQuery{
		PlayReports: PlayReports{
			Items:      []PlayReport{{Id: "play-3"}},
			TotalItems: 1,
		},
	}

	// Mock the Query method for the GraphQL client
	mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		vars := args.Get(2).(map[string]interface{})

		q := args.Get(1).(*playQuery)
		*q = mockResponse

		// Check default play type is applied
		assert.Equal(t, PlayTypeAll, vars["playType"], "Expected playType to be PlayTypeAll by default")

		// Ensure that track filters are applied correctly
		assert.Equal(t, []graphql.String{graphql.String("track-2")}, vars["trackIds"], "Expected trackIds to contain 'track-2'")
		assert.Empty(t, vars["trackInviteIds"], "Expected trackInviteIds to be empty")
	}).Return(nil).Once()

	// Define partial filters using Functional Options
	options := []Option{
		WithTrackIDs("track-2"),
	}

	// Execute GetPlays with partial filters
	from := time.Now().AddDate(0, 0, -30) // 30 days ago
	to := time.Now()
	take := 10
	skip := 0
	plays, totalItems, err := client.GetPlays(from, to, take, skip, options...)

	// Assert the results
	assert.NoError(t, err, "Expected no error from GetPlays with partial filters")
	assert.Equal(t, 1, totalItems, "Expected TotalItems to be 1 with partial filters")
	assert.Equal(t, "play-3", plays[0].Id, "Expected Play ID to be 'play-3'")

	// Ensure the mock expectations are met
	mockClient.AssertExpectations(t)
}

// TestGetPlays_Error tests the GetPlays function when the GraphQL client returns an error.
func TestGetPlays_Error(t *testing.T) {
	mockClient := new(MockGraphQLClient)
	client := &Client{
		GraphQLClient: mockClient,
	}

	from := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2023, 1, 31, 23, 59, 59, 0, time.UTC)
	take := 10
	skip := 0

	// Set up the mock expectation to return an error
	mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Return(errors.New("graphql error")).Once()

	// Call the method without any options
	plays, totalItems, err := client.GetPlays(from, to, take, skip)

	// Assertions
	assert.Error(t, err, "Expected an error from GetPlays")
	assert.Empty(t, plays, "Expected plays to be empty on error")
	assert.Equal(t, 0, totalItems, "Expected TotalItems to be 0 on error")
	assert.Contains(t, err.Error(), "graphql error", "Expected error message to contain 'graphql error'")

	// Ensure the mock expectations are met
	mockClient.AssertExpectations(t)
}
