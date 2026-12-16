package instruqt

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Every query that selects a track must declare and pass $includeStatistics,
// defaulting to false and honouring WithStatistics().
func TestStatisticsAreOptIn(t *testing.T) {
	methods := map[string]func(*Client, ...Option) error{
		"GetTrackById":     func(c *Client, o ...Option) error { _, err := c.GetTrackById("t", o...); return err },
		"GetTrackBySlug":   func(c *Client, o ...Option) error { _, err := c.GetTrackBySlug("t", o...); return err },
		"GetTracks":        func(c *Client, o ...Option) error { _, err := c.GetTracks(o...); return err },
		"GetUserTrackById": func(c *Client, o ...Option) error { _, err := c.GetUserTrackById("u", "t", o...); return err },
		"GetSandbox":       func(c *Client, o ...Option) error { _, err := c.GetSandbox("s", o...); return err },
		"GetSandboxes":     func(c *Client, o ...Option) error { _, err := c.GetSandboxes(o...); return err },
		"GetInviteTracks":  func(c *Client, o ...Option) error { _, err := c.GetInviteTracks("i", o...); return err },
		"GetInvitesTracks": func(c *Client, o ...Option) error { _, err := c.GetInvitesTracks(o...); return err },
		"GetPlays": func(c *Client, o ...Option) error {
			_, _, err := c.GetPlays(time.Time{}, time.Time{}, 10, 0, o...)
			return err
		},
	}
	for name, call := range methods {
		for _, want := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				var opts []Option
				if want {
					opts = append(opts, WithStatistics())
				}
				mockClient := new(MockGraphQLClient)
				client := &Client{GraphQLClient: mockClient, Context: context.Background(), TeamSlug: "isovalent"}
				captured := errors.New("query captured")
				mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					request := captureGraphQLRequest(t, args)
					require.Contains(t, request.Query, "statistics @include(if: $includeStatistics)")
					require.Contains(t, request.Query, "$includeStatistics:Boolean!")
					require.Equal(t, graphql.Boolean(want), request.Variables["includeStatistics"])
				}).Return(captured).Once()
				require.ErrorIs(t, call(client, opts...), captured)
			})
		}
	}
}

func TestGetPlaysFieldOptions(t *testing.T) {
	vars := []string{"includeStatistics", "includeTrackInvite", "includeActivity", "includeReview", "includeCustomParameters"}
	for _, tc := range []struct {
		name string
		opts []Option
		want map[string]bool
	}{
		{"default", nil, map[string]bool{}},
		{"all", []Option{WithStatistics(), WithTrackInvite(), WithActivity(), WithPlayReview(), WithCustomParameters()},
			map[string]bool{"includeStatistics": true, "includeTrackInvite": true, "includeActivity": true, "includeReview": true, "includeCustomParameters": true}},
		{"activity only", []Option{WithActivity()}, map[string]bool{"includeActivity": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mockClient := new(MockGraphQLClient)
			client := &Client{GraphQLClient: mockClient, Context: context.Background(), TeamSlug: "isovalent"}
			captured := errors.New("query captured")
			mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
				request := captureGraphQLRequest(t, args)
				for _, v := range vars {
					require.True(t, strings.Contains(request.Query, "@include(if: $"+v+")"), v)
					require.Equal(t, graphql.Boolean(tc.want[v]), request.Variables[v], v)
				}
			}).Return(captured).Once()
			_, _, err := client.GetPlays(time.Time{}, time.Time{}, 10, 0, tc.opts...)
			require.ErrorIs(t, err, captured)
		})
	}
}

func TestGetPlayReportItemKeepsFullSelection(t *testing.T) {
	mockClient := new(MockGraphQLClient)
	client := &Client{GraphQLClient: mockClient, Context: context.Background(), TeamSlug: "isovalent"}
	captured := errors.New("query captured")
	mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		request := captureGraphQLRequest(t, args)
		for _, v := range []string{"includeStatistics", "includeTrackInvite", "includeActivity", "includeReview", "includeCustomParameters"} {
			require.Equal(t, graphql.Boolean(true), request.Variables[v], v)
		}
	}).Return(captured).Once()
	_, err := client.GetPlayReportItem("play123")
	require.ErrorIs(t, err, captured)
}
