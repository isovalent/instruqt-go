package instruqt

import (
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var updateQueryGoldens = flag.Bool("update-query-goldens", false, "Update generated GraphQL query fixtures after reviewing intentional changes")

func assertGraphQLQueryGolden(t *testing.T, method, query string) {
	t.Helper()
	path := filepath.Join("testdata", "queries", method+".graphql")
	if *updateQueryGoldens {
		require.NoError(t, os.WriteFile(path, []byte(query+"\n"), 0644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, strings.TrimSuffix(string(want), "\n"), query,
		"generated query changed; review the diff before updating with -update-query-goldens")
}

// Reuse the request-capture harness from common_test.go. Returning a sentinel
// error stops after the generated query; response loading is tested separately.
func TestGeneratedSandboxTrackQueries(t *testing.T) {
	methods := []struct {
		name string
		call func(*Client, ...Option) error
	}{
		{"GetSandbox", func(c *Client, opts ...Option) error {
			_, err := c.GetSandbox("selected-sandbox", opts...)
			return err
		}},
		{"GetSandboxes", func(c *Client, opts ...Option) error {
			_, err := c.GetSandboxes(opts...)
			return err
		}},
		{"GetUserTrackById", func(c *Client, opts ...Option) error {
			_, err := c.GetUserTrackById("user123", "track123", opts...)
			return err
		}},
		{"GetPlayReportItem", func(c *Client, opts ...Option) error {
			_, err := c.GetPlayReportItem("play123", opts...)
			return err
		}},
		{"GetPlays", func(c *Client, opts ...Option) error {
			_, _, err := c.GetPlays(time.Time{}, time.Time{}, 10, 0, opts...)
			return err
		}},
		{"GetChallenges", func(c *Client, _ ...Option) error {
			_, err := c.GetChallenges("track123")
			return err
		}},
		{"GetUserChallenge", func(c *Client, opts ...Option) error {
			_, err := c.GetUserChallenge("user123", "challenge123", opts...)
			return err
		}},
	}
	type queryVariant struct {
		name string
		opts []Option
	}
	variants := []queryVariant{
		{"default", nil},
		{"challenges", []Option{WithChallenges()}},
		{"pool", []Option{WithHotStartPool()}},
		{"challenges-and-pool", []Option{WithChallenges(), WithHotStartPool()}},
		{"user", []Option{WithUser()}},
	}
	for _, method := range methods {
		selectedVariants := variants[:1]
		switch method.name {
		case "GetSandbox", "GetSandboxes":
			selectedVariants = variants[:4]
		case "GetUserTrackById", "GetPlayReportItem", "GetPlays":
			selectedVariants = variants[:2]
			if method.name == "GetPlays" {
				selectedVariants = []queryVariant{variants[0], variants[1], variants[4]}
			}
		}
		for _, variant := range selectedVariants {
			t.Run(method.name+"/"+variant.name, func(t *testing.T) {
				mockClient := new(MockGraphQLClient)
				client := &Client{GraphQLClient: mockClient, Context: context.Background(), TeamSlug: "isovalent"}
				captured := errors.New("query captured")
				mockClient.On("Query", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					request := captureGraphQLRequest(t, args)
					assertGraphQLQueryGolden(t, method.name, request.Query)
					if method.name == "GetPlays" {
						require.Equal(t, graphql.Boolean(variant.name == "challenges"), request.Variables["includeChallenges"])
						require.Equal(t, graphql.Boolean(variant.name == "user"), request.Variables["includeUser"])
					} else if method.name == "GetPlayReportItem" {
						require.Equal(t, graphql.Boolean(true), request.Variables["includeUser"])
					}
				}).Return(captured).Once()
				require.ErrorIs(t, method.call(client, variant.opts...), captured)
				mockClient.AssertExpectations(t)
			})
		}
	}
}
