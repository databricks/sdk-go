// Package oidc provides utilities for working with OIDC ID tokens.
//
// This package is experimental and subject to change.
package oidc

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/databricks/sdk-go/core/apierr"
)

// IDToken represents an OIDC ID token that can be exchanged for a Databricks
// access token.
type IDToken struct {
	Value string
}

// IDTokenProvider is anything that returns an IDToken given an audience.
type IDTokenProvider interface {
	IDToken(ctx context.Context, audience string) (*IDToken, error)
}

// IDTokenProviderFn is an adapter to allow the use of ordinary functions as
// IDTokenProvider.
//
// Example:
//
//	   ts := IDTokenProviderFn(func(ctx context.Context, aud string) (*IDToken, error) {
//			return &IDToken{}, nil
//	   })
type IDTokenProviderFn func(ctx context.Context, audience string) (*IDToken, error)

func (fn IDTokenProviderFn) IDToken(ctx context.Context, audience string) (*IDToken, error) {
	return fn(ctx, audience)
}

// NewEnvIDTokenProvider returns an IDTokenProvider that reads the IDtoken from
// environment variable env.
//
// Note that the IDTokenProvider does not cache the token and will read the token
// from environment variable env each time.
func NewEnvIDTokenProvider(env string) IDTokenProvider {
	return IDTokenProviderFn(func(ctx context.Context, _ string) (*IDToken, error) {
		t := os.Getenv(env)
		if t == "" {
			return nil, fmt.Errorf("missing env var %q", env)
		}
		return &IDToken{Value: t}, nil
	})
}

// NewFileTokenProvider returns an IDTokenProvider that reads the ID token from a
// file. The file should contain a single line with the token.
func NewFileTokenProvider(path string) IDTokenProvider {
	return IDTokenProviderFn(func(ctx context.Context, _ string) (*IDToken, error) {
		if path == "" {
			return nil, fmt.Errorf("missing path")
		}
		t, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("file %q does not exist", path)
			}
			return nil, err
		}
		if len(t) == 0 {
			return nil, fmt.Errorf("file %q is empty", path)
		}
		return &IDToken{Value: string(t)}, nil
	})
}

// defaultIDTokenRequestTimeout bounds an ID token request, its response body
// included, when the caller sets no timeout, so that a stalled endpoint can't
// block token acquisition, and the lock of a cached token provider, for good.
const defaultIDTokenRequestTimeout = 60 * time.Second

// idTokenHTTPClient returns the client that sends an ID token request: a
// client with [defaultIDTokenRequestTimeout] when client is nil, a copy of
// client with that timeout when client has none, and client itself otherwise.
// client is never modified, since the caller may share it.
func idTokenHTTPClient(client *http.Client) *http.Client {
	if client == nil {
		return &http.Client{Timeout: defaultIDTokenRequestTimeout}
	}
	if client.Timeout != 0 {
		return client
	}
	withTimeout := *client
	withTimeout.Timeout = defaultIDTokenRequestTimeout
	return &withTimeout
}

// Bound memory consumed by oversized error response bodies.
const maxErrorBodyBytes = 4096

// responseError is a non-2xx response to an ID token request. Its message
// holds the status and the body, which [apierr.APIError.Error] leaves out when
// the body isn't a Databricks error, such as a GitHub or Azure DevOps error. It
// wraps the [apierr.APIError] so that retriers can classify the status.
type responseError struct {
	statusCode int
	body       []byte

	// readErr is the error that stopped reading the body, if any. The body
	// then holds only what was read before it.
	readErr error

	// apiErr is nil for a 3xx status, which [apierr.FromHTTP] doesn't treat
	// as an error.
	apiErr *apierr.APIError
}

// newResponseError reads the error response resp. A body that can't be read
// in full still gives an error with the status, which retriers classify on.
func newResponseError(ctx context.Context, resp *http.Response) *responseError {
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	if ctx.Err() != nil {
		readErr = ctx.Err()
	}
	in := apierr.HTTPInput{
		Request:    resp.Request,
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
	}
	// A read error may leave an incomplete body that isn't valid to parse.
	if readErr == nil {
		in.Body = body
	}
	return &responseError{
		statusCode: resp.StatusCode,
		body:       body,
		readErr:    readErr,
		apiErr:     apierr.FromHTTP(in),
	}
}

func (e *responseError) Error() string {
	if e.readErr != nil {
		return fmt.Sprintf("http %d: reading response body: %v", e.statusCode, e.readErr)
	}
	return fmt.Sprintf("http %d: %s", e.statusCode, e.body)
}

// Unwrap returns the [apierr.APIError], for retriers, and the error that
// stopped reading the body, so that callers can tell a canceled context or a
// passed deadline.
func (e *responseError) Unwrap() []error {
	var errs []error
	if e.apiErr != nil {
		errs = append(errs, e.apiErr)
	}
	if e.readErr != nil {
		errs = append(errs, e.readErr)
	}
	return errs
}
