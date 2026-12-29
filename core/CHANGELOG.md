# Version changelog

## Release v0.7.0 (2026-12-29)

## Release v0.6.0 (2026-12-21)

### Bug Fixes
* `types.NewFieldMask` and `types.FieldMask.UnmarshalJSON` now skip empty paths, such as the trailing one in `display_name,`, instead of failing with `path is empty`.

## Release v0.5.0 (2026-12-17)

### Bug Fixes
* `types.NewFieldMask` and `types.FieldMask.UnmarshalJSON` now fail with an error for a mask that has `*` beside another path, such as `*,display_name`. Before, such a mask became `*`, which replaces the whole resource.

## Release v0.4.0 (2026-12-16)

## Release v0.3.0 (2026-12-10)

### New Features and Improvements
* `apierr.APIError` now has `HTTPMethod` and `HTTPPath`, which return the method and URL path of the request that failed, such as `GET` and `/api/2.0/clusters/get`. The new `apierr.FromHTTP(apierr.HTTPInput{...})` builds an `APIError` that keeps them, and the SDK's clients now use it. `apierr.FromHTTPError` is deprecated in favor of `apierr.FromHTTP` and still builds an `APIError` without request metadata.

## Release v0.2.0 (2026-12-02)

### New Features and Improvements
* `ops.Execute` and `ops.ExecuteWithResult` now keep the error of the last attempt when the context ends, or the limiter fails, after a failed attempt. The message of the returned error names that error, and the new `ops.LastError` returns it. `errors.Is` and `errors.As` still match only the context or limiter error, so error handling that reads the API code or status does not change.

## Release v0.1.0 (2026-10-02)

### New Features and Improvements
* Beta release.

## Release v0.0.1 (2026-10-01)

## Release v0.0.1-dev.8 (2026-09-10)

## Release v0.0.1-dev.7 (2026-09-08)

## Release v0.0.1-dev.6 (2026-09-07)

## Release v0.0.1-dev.5 (2026-09-06)

## Release v0.0.1-dev.4 (2026-09-05)

## Release v0.0.1-dev.3 (2026-09-03)

## Release v0.0.1-dev.2 (2026-09-02)

## Release v0.0.1-dev.1 (2026-08-20)
