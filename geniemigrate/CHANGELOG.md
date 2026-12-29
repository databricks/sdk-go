# Version changelog

## Release v0.9.0 (2026-12-29)

## Release v0.8.0 (2026-12-21)

### API Changes
* [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/geniemigrate/v1#Client) now has `GetOperation`, which gets a long-running operation by its name, such as the operation that `ConvertProjectFiles` starts. It returns the operation as a [v1.Operation](https://pkg.go.dev/github.com/databricks/sdk-go/geniemigrate/v1#Operation), with its name, metadata, `done` flag, error, and response. Marshaling the returned `Operation` to JSON gives the operation that the server returned.

## Release v0.7.0 (2026-12-17)

## Release v0.6.0 (2026-12-16)

## Release v0.5.0 (2026-12-10)

## Release v0.4.0 (2026-12-07)

## Release v0.3.0 (2026-12-03)

## Release v0.2.0 (2026-12-02)

## Release v0.1.0 (2026-11-25)
