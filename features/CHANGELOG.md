# Version changelog

## Release v0.36.0 (2026-12-30)

### API Changes
* Add `RangeMode` field for [v1.BackfillFeaturesRequest](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#BackfillFeaturesRequest).
* Add `View` field for [v1.GetMaterializationSetRequest](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#GetMaterializationSetRequest).
* Add `View` field for [v1.GetMaterializedFeatureRequest](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#GetMaterializedFeatureRequest).
* Add `Readiness` and `ActiveOperation` fields for [v1.MaterializationSet](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#MaterializationSet).
* Add `Readiness` field for [v1.MaterializedFeature](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#MaterializedFeature).

## Release v0.35.0 (2026-12-29)

## Release v0.34.0 (2026-12-23)

## Release v0.33.0 (2026-12-21)

### API Changes
* [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#Client) now has `GetOperation`, which gets a long-running operation by its name, such as the operation that `BackfillFeatures` starts. It returns the operation as a [v1.Operation](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#Operation), with its name, metadata, `done` flag, error, and response. Marshaling the returned `Operation` to JSON gives the operation that the server returned.

## Release v0.32.0 (2026-12-17)

### API Changes
* Add `RefreshCutoffOffset` field for [v1.SawtoothWindow](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#SawtoothWindow).

## Release v0.31.0 (2026-12-16)

### API Changes
* Add `MaxRowsPerSecond` field for [v1.StreamingMode](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#StreamingMode).

## Release v0.30.0 (2026-12-10)

### API Changes
* Add `StepDuration`, `StepPolicy` and `EffectiveStepDuration` fields for [v1.SawtoothWindow](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#SawtoothWindow).

## Release v0.29.0 (2026-12-09)

### API Changes
* [Breaking] Remove `Step` field for [v1.SawtoothWindow](https://pkg.go.dev/github.com/databricks/sdk-go/features/v1#SawtoothWindow).

## Release v0.28.0 (2026-12-07)

## Release v0.27.0 (2026-12-03)

## Release v0.26.0 (2026-12-02)

## Release v0.25.0 (2026-11-25)

## Release v0.24.0 (2026-11-23)

## Release v0.23.0 (2026-11-17)

## Release v0.22.0 (2026-11-16)

## Release v0.21.0 (2026-11-12)

### New Features and Improvements
* Structs in this package implement `json.Marshaler` and `json.Unmarshaler`, so they can be stored as JSON and read back.

### Breaking Changes
* `json.Marshal` and `json.Unmarshal` on structs in this package use a different JSON format than before.

## Release v0.20.0 (2026-11-11)

## Release v0.19.0 (2026-11-10)

## Release v0.18.0 (2026-11-09)

## Release v0.17.0 (2026-11-05)

## Release v0.16.0 (2026-11-04)

## Release v0.15.0 (2026-11-03)

## Release v0.14.0 (2026-11-02)

## Release v0.13.0 (2026-10-29)

## Release v0.12.0 (2026-10-26)

## Release v0.11.0 (2026-10-22)

## Release v0.10.0 (2026-10-21)

## Release v0.9.0 (2026-10-13)

## Release v0.8.0 (2026-10-09)

## Release v0.7.0 (2026-10-08)

## Release v0.6.0 (2026-10-07)

## Release v0.5.0 (2026-10-06)

## Release v0.4.0 (2026-10-04)

## Release v0.3.0 (2026-10-03)

## Release v0.2.0 (2026-10-02)

### New Features and Improvements
* Beta release.

## Release v0.1.0 (2026-10-02)

## Release v0.0.1 (2026-10-01)

## Release v0.0.1-dev.18 (2026-09-30)

## Release v0.0.1-dev.17 (2026-09-29)

## Release v0.0.1-dev.16 (2026-09-26)

## Release v0.0.1-dev.15 (2026-09-24)

## Release v0.0.1-dev.14 (2026-09-23)

## Release v0.0.1-dev.13 (2026-09-19)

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
