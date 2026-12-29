# Version changelog

## Release v0.20.0 (2026-12-29)

## Release v0.19.0 (2026-12-23)

## Release v0.18.0 (2026-12-22)

### Bug Fixes
* Send no `X-Databricks-Workspace-Id` header on the account-level methods of [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/networking/v1#Client) whose path holds a resource name under an account, such as `accounts/my-account/endpoints/my-endpoint`: `CreateEndpoint`, `DeleteEndpoint`, `GetEndpoint`, `ListEndpoints`, `CreatePrivateNetworkGateway`, `DeletePrivateNetworkGateway`, `GetPrivateNetworkGateway`, `GetPrivateNetworkGatewayOperation`, `ListPrivateNetworkGateways`, and `UpdatePrivateNetworkGateway`. Before, a client created with a workspace ID sent that ID on these methods, so a host that serves both the account and its workspaces could route the request to the workspace instead of the account.

## Release v0.17.0 (2026-12-21)

### API Changes
* [v1.Client](https://pkg.go.dev/github.com/databricks/sdk-go/networking/v1#Client) now has `GetPrivateNetworkGatewayOperation`, which gets a long-running operation by its name, such as the operation that `CreatePrivateNetworkGateway` starts. It returns the operation as a [v1.Operation](https://pkg.go.dev/github.com/databricks/sdk-go/networking/v1#Operation), with its name, metadata, `done` flag, error, and response. Marshaling the returned `Operation` to JSON gives the operation that the server returned.
* Add `ManagedClientApplication` field for [v1.IngressNetworkPolicy_PublicRequestOrigin](https://pkg.go.dev/github.com/databricks/sdk-go/networking/v1#IngressNetworkPolicy_PublicRequestOrigin).

## Release v0.16.0 (2026-12-17)

### API Changes
* Add `CrossWorkspacePolicy` field for [v1.AccountNetworkPolicy](https://pkg.go.dev/github.com/databricks/sdk-go/networking/v1#AccountNetworkPolicy).

## Release v0.15.0 (2026-12-16)

## Release v0.14.0 (2026-12-10)

## Release v0.13.0 (2026-12-07)

## Release v0.12.0 (2026-12-02)

## Release v0.11.0 (2026-11-25)

## Release v0.10.0 (2026-11-18)

## Release v0.9.0 (2026-11-12)

### New Features and Improvements
* Structs in this package implement `json.Marshaler` and `json.Unmarshaler`, so they can be stored as JSON and read back.

### Breaking Changes
* `json.Marshal` and `json.Unmarshal` on structs in this package use a different JSON format than before.

## Release v0.8.0 (2026-11-11)

## Release v0.7.0 (2026-11-10)

## Release v0.6.0 (2026-11-02)

## Release v0.5.0 (2026-10-22)

## Release v0.4.0 (2026-10-15)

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
