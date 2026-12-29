# Version changelog

## Release v0.16.0 (2026-12-29)

## Release v0.15.0 (2026-12-21)

### API Changes
* Add `EventRecoveryQueue`, `EffectiveEventRecoveryQueue`, `HealthChecks` and `EffectiveHealthChecks` fields for [v1.Datasource](https://pkg.go.dev/github.com/databricks/sdk-go/lakewatch/v1#Datasource).

## Release v0.14.0 (2026-12-17)

### API Changes
* [Breaking] Remove `Revision` and `ReleaseNotes` fields for [v1.ContentLibraryRule](https://pkg.go.dev/github.com/databricks/sdk-go/lakewatch/v1#ContentLibraryRule).

## Release v0.13.0 (2026-12-16)

### API Changes
* Add `GetContentLibraryRule` and `ListContentLibraryRules` methods for [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/lakewatch/v1#Client).

## Release v0.12.0 (2026-12-14)

### API Changes
* Add `Cribl` field for [v1.Envelope](https://pkg.go.dev/github.com/databricks/sdk-go/lakewatch/v1#Envelope).
* Add `IngestHistoricalData` field for [v1.UnityCatalogConnection](https://pkg.go.dev/github.com/databricks/sdk-go/lakewatch/v1#UnityCatalogConnection).
* Make `Path` field optional for [v1.JsonArrayEnvelope](https://pkg.go.dev/github.com/databricks/sdk-go/lakewatch/v1#JsonArrayEnvelope).
* [Breaking] Remove `Slack` field for [v1.ExportConfig](https://pkg.go.dev/github.com/databricks/sdk-go/lakewatch/v1#ExportConfig).

## Release v0.11.0 (2026-12-10)

### API Changes
* Add `FileArrival` field for [v1.Schedule](https://pkg.go.dev/github.com/databricks/sdk-go/lakewatch/v1#Schedule).

## Release v0.10.0 (2026-12-07)

## Release v0.9.0 (2026-12-02)

## Release v0.8.0 (2026-11-24)

## Release v0.7.0 (2026-11-23)

## Release v0.6.0 (2026-11-17)

## Release v0.5.0 (2026-11-12)

### New Features and Improvements
* Structs in this package implement `json.Marshaler` and `json.Unmarshaler`, so they can be stored as JSON and read back.

### Breaking Changes
* `json.Marshal` and `json.Unmarshal` on structs in this package use a different JSON format than before.

## Release v0.4.0 (2026-11-11)

## Release v0.3.0 (2026-11-10)

## Release v0.2.0 (2026-11-09)

## Release v0.1.0 (2026-11-04)
