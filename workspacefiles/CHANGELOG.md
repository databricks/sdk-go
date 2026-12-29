# Version changelog

## Release v0.12.0 (2026-12-29)

## Release v0.11.0 (2026-12-21)

## Release v0.10.0 (2026-12-17)

## Release v0.9.0 (2026-12-16)

### Bug Fixes
* Send `ImportRequest.Content` set to an empty value, `[]byte{}`, as `""` in the request. Before, the SDK left it out of the request, as it still does for a `nil` `Content`.

## Release v0.8.0 (2026-12-14)

### API Changes
* Change [workspacefiles/v2](https://pkg.go.dev/github.com/databricks/sdk-go/workspacefiles/v2) package from PRIVATE_PREVIEW to PUBLIC_BETA stability.

## Release v0.7.0 (2026-12-10)

### API Changes
* Add [workspacefiles/v2](https://pkg.go.dev/github.com/databricks/sdk-go/workspacefiles/v2) package.
* Add `ListObjects` method for [v2.Client](https://pkg.go.dev/github.com/databricks/sdk-go/workspacefiles/v2#Client).

## Release v0.6.0 (2026-12-02)

## Release v0.5.0 (2026-11-16)

## Release v0.4.0 (2026-11-12)

### New Features and Improvements
* Structs in this package implement `json.Marshaler` and `json.Unmarshaler`, so they can be stored as JSON and read back.

### Breaking Changes
* `json.Marshal` and `json.Unmarshal` on structs in this package use a different JSON format than before.

## Release v0.3.0 (2026-11-11)

## Release v0.2.0 (2026-11-10)

## Release v0.1.0 (2026-10-20)
