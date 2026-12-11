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

- `GetSandbox()` and `GetSandboxes()` no longer request `hot_start_pool` by
  default. `Sandbox.Hot_Start_Pool` is therefore `nil` unless explicitly
  requested. Add `WithHotStartPool()` to calls that need pool metadata:

  ```go
  sandbox, err := client.GetSandbox(id, instruqt.WithHotStartPool())
  sandboxes, err := client.GetSandboxes(instruqt.WithHotStartPool())
  ```

  The field may still be `nil` when requested if the sandbox has no associated
  pool. Other sandbox fields and query filters are unchanged.
