# Changelog

## Unreleased

### Added

- `GetTeamStatistics(start, end, ...)` returns team-wide `started_total`,
  `completed_total` and `restarted_total` from Instruqt's `teamStatistics`
  query in one request. It supports `WithTrackIDs` and the new
  `WithFilterDevelopers` and `WithTrackStatistics` options. Per-track
  `track_statistics` are opt-in, since Instruqt runs extra queries for each
  track.

### Fixed

- `GetPlays(..., WithChallenges())` now populates `Track.Challenges` for each
  returned play report in the original GraphQL request. Challenges remain
  omitted by default, with no per-report follow-up requests.

- `GetSandbox(..., WithChallenges())` and `GetSandboxes(WithChallenges())` now
  populate per-session challenge state in their original GraphQL request.
  Challenges remain omitted by default, and enabling them does not enable hot
  start pool details. List queries do not make per-sandbox follow-up requests.

### Breaking changes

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
