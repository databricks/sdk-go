# Version changelog

## Release v0.16.0 (2026-12-29)

## Release v0.15.0 (2026-12-22)

### Bug Fixes
* Send no `X-Databricks-Workspace-Id` header on the account-level methods of [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/disasterrecovery/v1#Client) whose path holds a resource name under an account, such as `accounts/my-account/failover-groups/my-group`: `CreateFailoverGroup`, `DeleteFailoverGroup`, `FailoverFailoverGroup`, `GetFailoverGroup`, `ListFailoverGroups`, `RefreshAssetReplicationConfig`, `UpdateFailoverGroup`, `CreateStableUrl`, `DeleteStableUrl`, `GetStableUrl`, and `ListStableUrls`. Before, a client created with a workspace ID sent that ID on these methods, so a host that serves both the account and its workspaces could route the request to the workspace instead of the account.

## Release v0.14.0 (2026-12-21)

## Release v0.13.0 (2026-12-17)

## Release v0.12.0 (2026-12-16)

### API Changes
* Add `RefreshAssetReplicationConfig` method for [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/disasterrecovery/v1#Client).

## Release v0.11.0 (2026-12-10)

## Release v0.10.0 (2026-12-07)

## Release v0.9.0 (2026-12-02)

## Release v0.8.0 (2026-11-17)

## Release v0.7.0 (2026-11-12)

### New Features and Improvements
* Structs in this package implement `json.Marshaler` and `json.Unmarshaler`, so they can be stored as JSON and read back.

### Breaking Changes
* `json.Marshal` and `json.Unmarshal` on structs in this package use a different JSON format than before.

## Release v0.6.0 (2026-11-11)

## Release v0.5.0 (2026-11-10)

## Release v0.4.0 (2026-10-19)

## Release v0.3.0 (2026-10-13)

## Release v0.2.0 (2026-10-06)

## Release v0.1.0 (2026-10-02)

### New Features and Improvements
* Beta release.

## Release v0.0.1 (2026-10-01)

## Release v0.0.1-dev.13 (2026-09-30)

## Release v0.0.1-dev.12 (2026-09-23)

## Release v0.0.1-dev.11 (2026-09-17)

## Release v0.0.1-dev.10 (2026-09-16)

## Release v0.0.1-dev.9 (2026-09-15)

## Release v0.0.1-dev.8 (2026-09-10)

## Release v0.0.1-dev.7 (2026-09-08)

## Release v0.0.1-dev.6 (2026-09-07)

## Release v0.0.1-dev.5 (2026-09-06)

## Release v0.0.1-dev.4 (2026-09-05)

## Release v0.0.1-dev.3 (2026-09-03)

## Release v0.0.1-dev.2 (2026-09-02)

## Release v0.0.1-dev.1 (2026-08-20)
