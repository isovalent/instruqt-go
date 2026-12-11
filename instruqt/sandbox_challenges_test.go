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
)

type sandboxChallengeTransport func(*http.Request) (*http.Response, error)

func (f sandboxChallengeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSandboxChallengeSelectionForSingleAndListQueries(t *testing.T) {
	for _, method := range []string{"GetSandbox", "GetSandboxes"} {
		for _, challenges := range []bool{false, true} {
			for _, pool := range []bool{false, true} {
				name := method + "/default"
				if challenges {
					name += "/challenges"
				}
				if pool {
					name += "/pool"
				}
				t.Run(name, func(t *testing.T) {
					calls := 0
					transport := sandboxChallengeTransport(func(r *http.Request) (*http.Response, error) {
						calls++
						var request struct {
							Query     string
							Variables map[string]any
						}
						if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
							t.Fatal(err)
						}
						if request.Variables["includeChallenges"] != challenges || request.Variables["includeHotStartPool"] != pool {
							t.Fatalf("options are not independent: %+v", request.Variables)
						}
						if !strings.Contains(request.Query, "challenges @include(if: $includeChallenges)") {
							t.Fatalf("missing challenge selection: %s", request.Query)
						}
						deadline, ok := r.Context().Deadline()
						if !ok || time.Until(deadline) > 5*time.Second {
							t.Fatal("caller deadline was not propagated")
						}
						track := map[string]any{"id": "track123", "slug": "test-track", "title": "Test Track"}
						if challenges {
							track["challenges"] = []any{map[string]any{"id": "done", "status": "completed"}, map[string]any{"id": "current", "status": "started"}}
						}
						node := map[string]any{"id": "selected-sandbox", "state": "active", "track": track, "invite": map[string]any{"id": "invite123"}, "user": map[string]any{"id": "user123"}}
						if pool {
							node["hot_start_pool"] = map[string]any{"id": "pool123"}
						}
						var data any
						if method == "GetSandbox" {
							if request.Variables["id"] != "selected-sandbox" {
								t.Fatal("lost sandbox filter")
							}
							data = map[string]any{"sandbox": node}
						} else {
							states := request.Variables["state"].([]any)
							if len(states) != 1 || states[0] != "active" || request.Variables["user_name_or_id"] != "user123" {
								t.Fatal("lost list filters")
							}
							data = map[string]any{"sandboxes": map[string]any{"nodes": []any{node, node}}}
						}
						body, err := json.Marshal(map[string]any{"data": data})
						if err != nil {
							t.Fatal(err)
						}
						return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(body)))}, nil
					})
					client := &Client{Context: context.Background(), GraphQLClient: graphql.NewClient("https://instruqt.invalid/graphql", &http.Client{Transport: transport})}
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					opts := []Option{}
					if challenges {
						opts = append(opts, WithChallenges())
					}
					if pool {
						opts = append(opts, WithHotStartPool())
					}
					var sandboxes []Sandbox
					var err error
					if method == "GetSandbox" {
						var sandbox Sandbox
						sandbox, err = client.WithContext(ctx).GetSandbox("selected-sandbox", opts...)
						sandboxes = []Sandbox{sandbox}
					} else {
						opts = append(opts, WithStates(SandboxStateActive), WithUserIDs("user123"))
						sandboxes, err = client.WithContext(ctx).GetSandboxes(opts...)
					}
					if err != nil {
						t.Fatal(err)
					}
					if calls != 1 {
						t.Fatalf("made %d requests; expected a single query", calls)
					}
					wantCount := 1
					if method == "GetSandboxes" {
						wantCount = 2
					}
					if len(sandboxes) != wantCount {
						t.Fatalf("returned %d sandboxes; want %d", len(sandboxes), wantCount)
					}
					for _, sandbox := range sandboxes {
						if sandbox.Id != "selected-sandbox" || sandbox.Track.Id != "track123" || sandbox.Track.Title != "Test Track" || sandbox.User.Id != "user123" || sandbox.Invite.Id != "invite123" || sandbox.State != "active" {
							t.Fatalf("lost sandbox metadata: %+v", sandbox)
						}
						if challenges && (len(sandbox.Track.Challenges) != 2 || sandbox.Track.Challenges[1].Status != "started") {
							t.Fatal("lost per-session challenge state")
						}
						if !challenges && len(sandbox.Track.Challenges) != 0 {
							t.Fatal("returned unrequested challenges")
						}
						if pool && (sandbox.Hot_Start_Pool == nil || sandbox.Hot_Start_Pool.Id != "pool123") {
							t.Fatal("lost requested pool details")
						}
						if !pool && sandbox.Hot_Start_Pool != nil {
							t.Fatal("returned unrequested pool details")
						}
					}
				})
			}
		}
	}
}

func TestSandboxChallengeQueryErrorsAreReturned(t *testing.T) {
	for _, list := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		transport := sandboxChallengeTransport(func(r *http.Request) (*http.Response, error) {
			if err := r.Context().Err(); err != nil {
				return nil, err
			}
			return nil, errors.New("upstream unavailable")
		})
		client := &Client{Context: context.Background(), GraphQLClient: graphql.NewClient("https://instruqt.invalid/graphql", &http.Client{Transport: transport})}
		for _, parent := range []context.Context{ctx, context.Background()} {
			var err error
			if list {
				_, err = client.WithContext(parent).GetSandboxes(WithChallenges())
			} else {
				_, err = client.WithContext(parent).GetSandbox("selected-sandbox", WithChallenges())
			}
			if err == nil {
				t.Fatal("query error was masked")
			}
		}
	}
}

func TestSharedSandboxTrackQueryChallengeLoading(t *testing.T) {
	for _, method := range []string{"GetUserTrackById", "GetPlayReportItem", "GetPlays"} {
		for _, include := range []bool{false, true} {
			name := method + "/default"
			if include {
				name = method + "/WithChallenges"
			}
			t.Run(name, func(t *testing.T) {
				calls := 0
				transport := sandboxChallengeTransport(func(r *http.Request) (*http.Response, error) {
					calls++
					var request GraphQLRequest
					if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
						t.Fatal(err)
					}
					var body string
					if calls == 1 {
						wantNested := include && method == "GetPlays"
						if request.Variables["includeChallenges"] != wantNested || !strings.Contains(request.Query, "$includeChallenges:Boolean!") || !strings.Contains(request.Query, "challenges @include(if: $includeChallenges)") {
							t.Fatal("incorrect nested challenge selection")
						}
						switch method {
						case "GetUserTrackById":
							body = `{"data":{"track":{"id":"track123"}}}`
						case "GetPlayReportItem":
							body = `{"data":{"playReportItem":{"track":{"id":"track123"}}}}`
						case "GetPlays":
							body = `{"data":{"playReports":{"items":[{"id":"play123","track":{"id":"track123"}},{"id":"play456","track":{"id":"track123"}}],"totalItems":2}}}`
							if include {
								body = `{"data":{"playReports":{"items":[{"id":"play123","track":{"id":"track123","challenges":[{"id":"challenge123","status":"started"}]}},{"id":"play456","track":{"id":"track123","challenges":[{"id":"challenge123","status":"completed"}]}}],"totalItems":2}}}`
							}
						}
					} else if strings.Contains(request.Query, "challenges(trackID:") && request.Variables["trackId"] == "track123" {
						body = `{"data":{"challenges":[{"id":"challenge123"}]}}`
					} else if strings.Contains(request.Query, "challenge(userID:") && request.Variables["userId"] == "user123" && request.Variables["challengeId"] == "challenge123" {
						body = `{"data":{"challenge":{"id":"challenge123","status":"started"}}}`
					} else {
						t.Fatalf("unexpected follow-up query: %s", request.Query)
					}
					return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
				})
				client := &Client{Context: context.Background(), GraphQLClient: graphql.NewClient("https://instruqt.invalid/graphql", &http.Client{Transport: transport})}
				var opts []Option
				if include {
					opts = append(opts, WithChallenges())
				}
				var track SandboxTrack
				var err error
				switch method {
				case "GetUserTrackById":
					track, err = client.GetUserTrackById("user123", "track123", opts...)
				case "GetPlayReportItem":
					var report *PlayReport
					report, err = client.GetPlayReportItem("play123", opts...)
					if err == nil {
						track = report.Track
					}
				case "GetPlays":
					var reports []PlayReport
					var total int
					reports, total, err = client.GetPlays(time.Time{}, time.Time{}, 10, 0, opts...)
					if err == nil {
						if len(reports) != 2 || total != 2 || reports[0].Id != "play123" || reports[1].Id != "play456" {
							t.Fatal("lost play reports or pagination total")
						}
						track = reports[0].Track
						if include {
							other := reports[1].Track.Challenges
							if len(track.Challenges) != 1 || track.Challenges[0].Status != "started" || len(other) != 1 || other[0].Status != "completed" {
								t.Fatal("lost per-report challenge statuses")
							}
						} else if len(reports[1].Track.Challenges) != 0 {
							t.Fatal("unexpected challenges in second report")
						}
					}
				}
				if err != nil || track.Id != "track123" {
					t.Fatalf("lookup failed: track=%q err=%v", track.Id, err)
				}
				wantCalls := 1
				if include {
					if method != "GetPlays" {
						wantCalls = 2
					}
					if method == "GetUserTrackById" {
						wantCalls = 3
						if len(track.Challenges) != 1 || track.Challenges[0].Status != "started" {
							t.Fatal("lost existing user-specific challenge status")
						}
					}
					if len(track.Challenges) != 1 || track.Challenges[0].Id != "challenge123" {
						t.Fatal("lost requested challenge loading")
					}
				} else if len(track.Challenges) != 0 {
					t.Fatal("unexpected challenge loading")
				}
				if calls != wantCalls {
					t.Fatalf("got %d requests, want %d", calls, wantCalls)
				}
			})
		}
	}
}
