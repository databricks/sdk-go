# Version changelog

## Release v0.22.0 (2026-12-29)

## Release v0.21.0 (2026-12-22)

### API Changes
* Add `ComputeType` and `EffectiveComputeType` fields for [v1.App](https://pkg.go.dev/github.com/databricks/sdk-go/apps/v1#App).

## Release v0.20.0 (2026-12-21)

### API Changes
* [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/apps/v1#Client) now has `GetSpaceOperation`, which gets a long-running operation by its name, such as the operation that `CreateSpace` starts. It returns the operation as a [v1.Operation](https://pkg.go.dev/github.com/databricks/sdk-go/apps/v1#Operation), with its name, metadata, `done` flag, error, and response. Marshaling the returned `Operation` to JSON gives the operation that the server returned.
* Add `ScanSuppressedFindingsCount`, `ScanIntegrityProtected` and `ScanVulnerabilityDbUpdateTime` fields for [v1.AppDeployment](https://pkg.go.dev/github.com/databricks/sdk-go/apps/v1#AppDeployment).
* Add `SuppressedInSource`, `Aliases`, `Purl`, `InstalledVersion`, `FixedVersion`, `CvssScore`, `CvssVector` and `Category` fields for [v1.AppDeploymentScanFinding](https://pkg.go.dev/github.com/databricks/sdk-go/apps/v1#AppDeploymentScanFinding).

## Release v0.19.0 (2026-12-17)

### API Changes
* Add `RollbackAppDeployment` method for [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/apps/v1#Client).

## Release v0.18.0 (2026-12-16)

### Bug Fixes
* Send `AppThumbnail.Thumbnail` set to an empty value, `[]byte{}`, as `""` in the request. Before, the SDK left it out of the request, as it still does for a `nil` `Thumbnail`.

## Release v0.17.0 (2026-12-14)

## Release v0.16.0 (2026-12-10)

## Release v0.15.0 (2026-12-07)

## Release v0.14.0 (2026-12-03)

## Release v0.13.0 (2026-12-02)

## Release v0.12.0 (2026-11-25)

## Release v0.11.0 (2026-11-23)

## Release v0.10.0 (2026-11-16)

## Release v0.9.0 (2026-11-12)

### New Features and Improvements
* Structs in this package implement `json.Marshaler` and `json.Unmarshaler`, so they can be stored as JSON and read back.

### Breaking Changes
* `json.Marshal` and `json.Unmarshal` on structs in this package use a different JSON format than before.

## Release v0.8.0 (2026-11-11)

## Release v0.7.0 (2026-11-10)

## Release v0.6.0 (2026-10-13)

## Release v0.5.0 (2026-10-10)

## Release v0.4.0 (2026-10-07)

## Release v0.3.0 (2026-10-06)

## Release v0.2.0 (2026-10-03)

## Release v0.1.0 (2026-10-02)

### New Features and Improvements
* Beta release.

## Release v0.0.1 (2026-10-01)

## Release v0.0.1-dev.16 (2026-09-30)

## Release v0.0.1-dev.15 (2026-09-24)

## Release v0.0.1-dev.14 (2026-09-23)

## Release v0.0.1-dev.13 (2026-09-20)

## Release v0.0.1-dev.12 (2026-09-18)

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
