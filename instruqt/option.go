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

// instruqt/options.go

package instruqt

// Option defines a functional option for configuring methods.
// It allows modifying the behavior of query methods, such as including additional fields.
type Option func(*options)

// options holds configuration options for all methods.
// It includes flags and parameters that can be used by different methods.
type options struct {
	// Options for GenerateOneTimePlayToken
	userDetails *OneTimeTokenUserDetailsInput

	// Options for GetReview
	includePlay bool

	// Options for GetTrack*, GetSandbox and GetSandboxes
	includeChallenges bool
	includeReviews    bool

	// Options for GetInvite*
	includeTracks bool

	// Options for GetChallenge*
	includeAssignment        bool
	parseAssignmentVariables bool

	// Options for GetPlays
	includeUser             bool
	includeTrackInvite      bool
	includeActivity         bool
	includeReview           bool
	includeCustomParameters bool

	// Options for queries that select tracks
	includeStatistics bool

	trackIDs               []string
	trackInviteIDs         []string
	landingPageIDs         []string
	tags                   []string
	userIDs                []string
	playType               PlayType
	customParameterFilters []CustomParameterFilter
	ordering               *Ordering

	// Options for sandbox queries
	states              []SandboxState
	poolIDs             []string
	includeHotStartPool bool
}

// WithUserDetails associates user details with a generated one-time play token.
// Usage: GenerateOneTimePlayToken("trackID", WithUserDetails("Ada", "Lovelace", "ada@example.com"))
func WithUserDetails(firstName, lastName, email string) Option {
	return func(opts *options) {
		opts.userDetails = &OneTimeTokenUserDetailsInput{
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
		}
	}
}

// WithUser includes the user ID, team details, and profile in GetPlays results.
// GetPlays omits the user object by default. This option does not affect
// GetPlayReportItem, which always includes the user object.
func WithUser() Option {
	return func(opts *options) {
		opts.includeUser = true
	}
}

// WithStatistics includes track statistics (average review score) in queries
// that select tracks: GetTrack*, GetTracks, GetUserTrackById, GetSandbox*,
// GetPlays and GetInvite*Tracks. Instruqt computes this aggregate per track, so
// it is omitted by default. GetPlayReportItem always includes it.
func WithStatistics() Option {
	return func(opts *options) {
		opts.includeStatistics = true
	}
}

// WithTrackInvite includes the track invite in GetPlays results.
// GetPlayReportItem always includes it.
func WithTrackInvite() Option {
	return func(opts *options) {
		opts.includeTrackInvite = true
	}
}

// WithActivity includes the activity log of each play in GetPlays results.
// GetPlayReportItem always includes it.
func WithActivity() Option {
	return func(opts *options) {
		opts.includeActivity = true
	}
}

// WithPlayReview includes the review left on each play in GetPlays results.
// GetPlayReportItem always includes it.
func WithPlayReview() Option {
	return func(opts *options) {
		opts.includeReview = true
	}
}

// WithCustomParameters includes the custom parameters of each play in
// GetPlays results. This differs from WithCustomParameterFilter, which only
// filters plays. GetPlayReportItem always includes them.
func WithCustomParameters() Option {
	return func(opts *options) {
		opts.includeCustomParameters = true
	}
}

// CustomParameterFilter represents a filter for custom parameters in play reports.
type CustomParameterFilter struct {
	Key   string `json:"key"`   // The key of the custom parameter to filter by.
	Value string `json:"value"` // The value of the custom parameter to filter by.
}

// WithPlay is a functional option that configures methods to include the 'play' field in the query.
// Example usage: GetReview("reviewID", WithPlay())
func WithPlay() Option {
	return func(opts *options) {
		opts.includePlay = true
	}
}

// WithChallenges includes challenges in track, sandbox and play-report lookups.
// Example usage: GetTrackById("tracKID", WithChallenges())
func WithChallenges() Option {
	return func(opts *options) {
		opts.includeChallenges = true
	}
}

// WithReviews is a functional option to include reviews.
// Example usage: GetTrackById("tracKID", WithReviews())
func WithReviews() Option {
	return func(opts *options) {
		opts.includeReviews = true
	}
}

// WithTracks is a functional option to include tracks.
// Example usage: GetInvite("inviteID", WithTracks())
func WithTracks() Option {
	return func(opts *options) {
		opts.includeTracks = true
	}
}

// WithTrackIDs sets the TrackIDs filter for methods that support it.
// Usage: GetPlays(from, to, take, skip, WithTrackIDs("track1", "track2"))
func WithTrackIDs(ids ...string) Option {
	return func(opts *options) {
		opts.trackIDs = ids
	}
}

// WithTrackInviteIDs sets the TrackInviteIDs filter for methods that support it.
// Usage: GetPlays(from, to, take, skip, WithTrackInviteIDs("invite1", "invite2"))
func WithTrackInviteIDs(ids ...string) Option {
	return func(opts *options) {
		opts.trackInviteIDs = ids
	}
}

// WithTags sets the Tags filter for methods that support it.
// Usage: GetPlays(from, to, take, skip, WithTags("tag1", "tag2"))
func WithTags(tags ...string) Option {
	return func(opts *options) {
		opts.tags = tags
	}
}

// WithUserIDs sets the UserIDs filter for methods that support it.
// Usage: GetPlays(from, to, take, skip, WithUserIDs("user1", "user2"))
func WithUserIDs(ids ...string) Option {
	return func(opts *options) {
		opts.userIDs = ids
	}
}

// WithPlayType sets the PlayType filter for methods that support it.
// Usage: GetPlays(from, to, take, skip, WithPlayType(PlayTypeDeveloper))
func WithPlayType(pt PlayType) Option {
	return func(opts *options) {
		opts.playType = pt
	}
}

// WithStates sets the State filter for methods that support it.
// Usage: GetSandboxes(WithStates(SandboxStateActive, SandboxStateCreating))
func WithStates(states ...SandboxState) Option {
	return func(opts *options) {
		opts.states = states
	}
}

// WithPoolIDs sets the PoolIDs filter for methods that support it.
// Usage: GetSandboxes(WithPoolIDs("pool1", "pool2"))
func WithPoolIDs(ids ...string) Option {
	return func(opts *options) {
		opts.poolIDs = ids
	}
}

// WithHotStartPool includes the associated hot start pool in sandbox queries.
// By default, sandbox queries omit this nested field to keep responses small.
// Usage: GetSandboxes(WithStates(SandboxStateActive), WithHotStartPool())
func WithHotStartPool() Option {
	return func(opts *options) {
		opts.includeHotStartPool = true
	}
}

// WithCustomParameterFilter adds a custom parameter filter for methods that support it.
// Usage: GetPlays(from, to, take, skip, WithCustomParameterFilter("key", "value")
func WithCustomParameterFilter(key, value string) Option {
	return func(opts *options) {
		opts.customParameterFilters = append(opts.customParameterFilters, CustomParameterFilter{
			Key:   key,
			Value: value,
		})
	}
}

func WithAssignment() Option {
	return func(opts *options) {
		opts.includeAssignment = true
	}
}

// WithParsedAssignmentVariables configures challenge assignment retrieval to
// replace runtime variable placeholders when Instruqt has user/sandbox context.
func WithParsedAssignmentVariables() Option {
	return func(opts *options) {
		opts.includeAssignment = true
		opts.parseAssignmentVariables = true
	}
}

// OrderBy represents the fields by which plays can be ordered.
type OrderBy string

const (
	OrderByCompletionPercent OrderBy = "completion_percent"
	OrderByTimeSpent         OrderBy = "time_spent"
)

// Direction represents the sorting direction.
type Direction string

const (
	DirectionAsc  Direction = "Asc"
	DirectionDesc Direction = "Desc"
)

// Ordering represents the sorting parameters for plays.
type Ordering struct {
	OrderBy   OrderBy   // Must be "completion_percent" or "time_spent"
	Direction Direction // "Asc" or "Desc"
}

// WithOrdering sets the ordering parameters for methods that support it.
// Usage: GetPlays(from, to, take, skip, WithOrdering(OrderByCompletionPercent, DirectionDesc))
func WithOrdering(orderBy OrderBy, direction Direction) Option {
	return func(opts *options) {
		opts.ordering = &Ordering{
			OrderBy:   orderBy,
			Direction: direction,
		}
	}
}
