# Changelog

## Unreleased

### Fixed

- `GetPlays(..., WithChallenges())` now populates `Track.Challenges` for each
  returned play report in the original GraphQL request. Challenges remain
  omitted by default, with no per-report follow-up requests.

- `GetSandbox(..., WithChallenges())` and `GetSandboxes(WithChallenges())` now
  populate per-session challenge state in their original GraphQL request.
  Challenges remain omitted by default, and enabling them does not enable hot
  start pool details. List queries do not make per-sandbox follow-up requests.

### Breaking changes

- Queries that select tracks (`GetTrackById`, `GetTrackBySlug`, `GetTracks`,
  `GetUserTrackById`, `GetSandbox`, `GetSandboxes`, `GetPlays`,
  `GetInviteTracks`, `GetInvitesTracks`) no longer request
  `statistics { average_review_score }` by default. Instruqt computes it per
  track, and it dominated database load on large play reports. Pass
  `WithStatistics()` to keep `Track.Statistics.Average_review_score` populated.
  `GetInviteTracks` and `GetInvitesTracks` now accept options.

- `GetPlays()` no longer requests `TrackInvite`, `Activity`, `PlayReview` or
  `CustomParameters` by default. Pass `WithTrackInvite()`, `WithActivity()`,
  `WithPlayReview()` or `WithCustomParameters()` to include them.
  `WithCustomParameterFilter()` still filters without selecting the field.
  `GetPlayReportItem()` keeps all of these fields.

- `GetPlays()` no longer requests `User` by default. `PlayReport.User` is empty
  unless the caller passes `WithUser()`. Calls that read user ID, details, or
  profile must add that option. `WithUserIDs()` still filters plays but does not
  include user objects. `GetPlayReportItem()` continues to include `User`.

- `GetSandbox()` and `GetSandboxes()` no longer request `hot_start_pool` by
  default. `Sandbox.Hot_Start_Pool` is therefore `nil` unless explicitly
  requested. Add `WithHotStartPool()` to calls that need pool metadata:

  ```go
  sandbox, err := client.GetSandbox(id, instruqt.WithHotStartPool())
  sandboxes, err := client.GetSandboxes(instruqt.WithHotStartPool())
  ```

  The field may still be `nil` when requested if the sandbox has no associated
  pool. Other sandbox fields and query filters are unchanged.
