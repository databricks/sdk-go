# Version changelog

## Release v0.8.0 (2026-12-29)

## Release v0.7.0 (2026-12-21)

### Breaking Changes
* The GitHub Actions and Azure DevOps ID token providers in `auth/oidc` take an `*http.Client` instead of the Databricks SDK for Go's `*httpclient.ApiClient`. The affected constructors are `NewGithubIDTokenProvider(client *http.Client, actionsIDTokenRequestURL, actionsIDTokenRequestToken string)` and `NewAzureDevOpsIDTokenProvider(client *http.Client)`. The providers retry HTTP 429 and 504 responses and transient network errors for up to 5 minutes. A request attempt that returns `context.DeadlineExceeded` is not retried unless it has received a 429 or 504 response. The providers no longer apply the rate limit of `httpclient.ApiClient`. Each attempt, including its response body, is limited to 60 seconds when the client is nil or its `Timeout` is 0. The providers do not modify the client. A client with a `Timeout` keeps it. A returned 4xx or 5xx error wraps an `*apierr.APIError` with the response's status. An unfollowed 3xx response returns an error without an `*apierr.APIError`. The providers include at most 4096 bytes of an error response body in the returned error. If the retry window expires during backoff, the error wraps `context.DeadlineExceeded` and `ops.LastError` returns the last attempt's error.

## Release v0.6.0 (2026-12-17)

## Release v0.5.0 (2026-12-16)

## Release v0.4.0 (2026-12-10)

## Release v0.3.0 (2026-12-02)

## Release v0.2.0 (2026-10-06)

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
