# instruqt-go

[![Go Report Card](https://goreportcard.com/badge/github.com/isovalent/instruqt-go)](https://goreportcard.com/report/github.com/isovalent/instruqt-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/isovalent/instruqt-go.svg)](https://pkg.go.dev/github.com/isovalent/instruqt-go)
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)

`instruqt-go` is a Go client library for interacting with the Instruqt platform. It provides a simple and convenient way to programmatically access Instruqt's APIs, manage content, retrieve user data and track information.

## Features

- **Manage Instruqt Teams and Challenges**: Retrieve team information, challenges, and user progress.

## Installation

To install the `instruqt-go` library, run:

```shell
go get github.com/isovalent/instruqt-go
```


## Example Usage


```go
package main

import (
    "github.com/isovalent/instruqt-go/instruqt"
    "cloud.google.com/go/logging"
)

func main() {
    // Initialize the Instruqt client
    client := instruqt.NewClient("your-api-token", "your-team-slug")

    // Get all tracks
    tracks, err := client.GetTracks()

    // Add context to calls
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    clientWithTimeout := client.WithContext(ctx)
    userInfo, err := clientWithTimeout.GetUserInfo("user-id")

    // Attach a logger
    logClient, err := logging.NewClient(ctx, "some-gcp-project")
    if err != nil {
    	panic("failed to create log client")
    }
    stdLogger := logClient.Logger("my-std-logger")
    client.InfoLogger = stdLogger.StandardLogger(logging.Info)
}
```

## Sandbox hot start pool details

`GetSandbox()` and `GetSandboxes()` omit `hot_start_pool` by default. This avoids
fetching the nested pool data when only sandbox or participant details are needed.
To populate `Sandbox.Hot_Start_Pool`, explicitly opt in:

```go
sandbox, err := client.GetSandbox(sandboxID, instruqt.WithHotStartPool())
sandboxes, err := client.GetSandboxes(
    instruqt.WithStates(instruqt.SandboxStateActive),
    instruqt.WithHotStartPool(),
)
```

This is a breaking change from the previous default. See [the release notes](CHANGELOG.md).

## Sandbox and play report challenges

Sandbox queries and `GetPlays()` omit challenges by default. Opt in with
`WithChallenges()` to retrieve challenge state in the same request:

```go
sandbox, err := client.GetSandbox(sandboxID, instruqt.WithChallenges())
sandboxes, err := client.GetSandboxes(
    instruqt.WithStates(instruqt.SandboxStateActive),
    instruqt.WithChallenges(),
)
plays, total, err := client.GetPlays(from, to, 20, 0, instruqt.WithChallenges())
```

`GetPlays()` populates `Track.Challenges` for each returned report without
per-report follow-up requests.

This does not enable hot start pool details; add `WithHotStartPool()` separately
when those are needed. No per-sandbox follow-up requests are made for list
queries. Use `client.WithContext(ctx)` to bound or cancel the request.

## Play report users

`GetPlays()` omits the `User` object by default. Pass `WithUser()` when the
caller needs the user ID, team details, or profile:

```go
plays, total, err := client.GetPlays(from, to, 100, 0, instruqt.WithUser())
```

`WithUserIDs()` filters which plays are returned; it does not include their
user objects. `GetPlayReportItem()` continues to include its user object.

## Unified content session reports

`GetContentSessions()` queries the unified reporting API for both track and lab
sessions. Results include the content type, session progress, learner identity,
custom parameters, and timing. Pass a `ContentReportFilter` to narrow by content
type, content ID or slug, invite, user, tags, or custom parameters. Page sizes
must be between 1 and 100.

```go
sessions, total, err := client.GetContentSessions(from, to, 100, 0,
    &instruqt.ContentReportFilter{
        ContentTypes: []instruqt.ContentType{instruqt.ContentTypeTrack},
        UserIDs:      []string{"user-id"},
    },
    &instruqt.ContentSessionOrder{
        Field:     instruqt.ContentSessionOrderByProgress,
        Direction: instruqt.DirectionDesc,
    },
)
```

`GetContentSession()` retrieves one track or lab session by its ID. Pass the
session's stop time for track sessions when available to make the lookup faster.

## Team statistics

`GetTeamStatistics` returns team-wide started, completed and restarted totals
for a period in one request, with no paging. It is much cheaper than counting
`GetPlays` results.

```go
stats, err := client.GetTeamStatistics(start, end,
    instruqt.WithTrackIDs("track1", "track2"), // optional: only these tracks
    instruqt.WithFilterDevelopers(),           // optional: leave out team developers
    instruqt.WithTrackStatistics(),            // optional: per-track totals
)
```

Instruqt counts sessions that ended within the period, so sessions still
running are not included. Totals can be lower than `GetPlays` counts, which
include developer plays and sessions whose sandbox never started.

`WithTrackStatistics()` adds per-track totals (`TrackStatistics`, with each
track's ID and slug) in the same request. Instruqt runs extra queries for every
track when they are selected, so they are opt-in; only the totals are selected,
never series, challenges or happiness.

## Contributing

We welcome contributions! Please follow these steps to contribute:

1. Fork the repository.
2. Create a new branch with your feature or bug fix.
3. Make your changes and add tests.
4. Submit a pull request with a detailed description of your changes.

## Running Tests

To run the tests, use:

```shell
go test ./...
```


Make sure to write tests for any new functionality and ensure that all existing tests pass.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## Support

If you have any questions or need help, feel free to open an issue in the [GitHub repository](https://github.com/isovalent/instruqt-go/issues).

## Acknowledgments

- [Instruqt](https://instruqt.com/) for their amazing platform.
