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
	"context"
	"testing"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// GraphQLRequest captures the generated GraphQL document and variables passed
// to the client, allowing tests to assert request shape without network calls.
type GraphQLRequest struct {
	Query     string
	Variables map[string]any
}

func captureGraphQLRequest(t *testing.T, args mock.Arguments) GraphQLRequest {
	t.Helper()
	variables, ok := args.Get(2).(map[string]any)
	require.True(t, ok, "GraphQL client call should include a variables map")
	query, err := graphql.ConstructQuery(args.Get(1), variables)
	require.NoError(t, err)
	return GraphQLRequest{Query: query, Variables: variables}
}

// MockGraphQLClient is a mock of the GraphQLClient interface
type MockGraphQLClient struct {
	mock.Mock
}

func (m *MockGraphQLClient) Query(ctx context.Context, q any, variables map[string]any, opts ...graphql.Option) error {
	args := m.Called(ctx, q, variables)
	return args.Error(0)
}

func (m *MockGraphQLClient) Mutate(ctx context.Context, mutation any, variables map[string]any, opts ...graphql.Option) error {
	args := m.Called(ctx, mutation, variables)
	return args.Error(0)
}
