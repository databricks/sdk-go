package oidc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/databricks/sdk-go/core/apierr"
	"github.com/databricks/sdk-go/core/apierr/codes"
	"github.com/databricks/sdk-go/core/ops"
	"github.com/google/go-cmp/cmp"
)

type readFailureBody struct{ err error }

func (b readFailureBody) Read([]byte) (int, error) { return 0, b.err }
func (readFailureBody) Close() error               { return nil }

type contextFailureBody struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func (b contextFailureBody) Read([]byte) (int, error) {
	if b.cancel != nil {
		b.cancel()
	}
	<-b.ctx.Done()
	return 0, b.ctx.Err()
}
func (contextFailureBody) Close() error { return nil }

type apiErrorResult struct {
	Text    string
	Cause   string
	Status  int
	Code    codes.Code
	Message string
	Details apierr.ErrorDetails
	Body    []byte
	Header  http.Header
	Method  string
	Path    string
}

type retryResult struct {
	Token           *IDToken
	Error           string
	APIError        *apiErrorResult
	Calls           int
	MatchesCanceled bool
	MatchesDeadline bool
}

func retryProviders(t *testing.T, client *http.Client) map[string]IDTokenProvider {
	t.Helper()
	for k, v := range defaultEnv {
		t.Setenv(k, v)
	}
	azure, err := NewAzureDevOpsIDTokenProvider(client)
	if err != nil {
		t.Fatalf("NewAzureDevOpsIDTokenProvider(): %v", err)
	}
	return map[string]IDTokenProvider{
		"github": NewGithubIDTokenProvider(client, "https://example.com/token?version=1", "test-token"),
		"azure":  azure,
	}
}

func TestIDTokenProviders_retries(t *testing.T) {
	cases := []struct {
		name                string
		status              int
		body                string
		audience            string
		readErr             error
		err                 error
		retryAfter          string
		timeout             time.Duration
		truncatedBody       bool
		cancelBeforeHeaders bool
		cancelAfterHeaders  bool
		want                retryResult
	}{
		{name: "429 then success", status: 429, want: retryResult{Token: &IDToken{Value: "token"}, Calls: 2}},
		{name: "504 then success", status: 504, want: retryResult{Token: &IDToken{Value: "token"}, Calls: 2}},
		{name: "connection reset then success", err: syscall.ECONNRESET, want: retryResult{Token: &IDToken{Value: "token"}, Calls: 2}},
		{name: "connection refused then success", err: syscall.ECONNREFUSED, want: retryResult{Token: &IDToken{Value: "token"}, Calls: 2}},
		{name: "network timeout then success", err: &net.DNSError{Err: "i/o timeout", Name: "example.com", IsTimeout: true}, want: retryResult{Token: &IDToken{Value: "token"}, Calls: 2}},
		{name: "legacy I/O timeout is not retried", err: errors.New("i/o timeout"), want: retryResult{Error: "i/o timeout", Calls: 1}},
		{name: "429 with read error then success", status: 429, readErr: syscall.ECONNRESET, want: retryResult{Token: &IDToken{Value: "token"}, Calls: 2}},
		{name: "200 body timeout is not retried", status: 200, readErr: context.DeadlineExceeded, want: retryResult{Error: "reading response body: context deadline exceeded", Calls: 1, MatchesDeadline: true}},
		{name: "200 with malformed JSON", status: 200, body: `{"value":"token"}garbage`, want: retryResult{Error: "decoding response: invalid character 'g' after top-level value", Calls: 1}},
		{name: "transport deadline is not retried", err: context.DeadlineExceeded, want: retryResult{Error: "context deadline exceeded", Calls: 1, MatchesDeadline: true}},
		{name: "429 honors Retry-After", status: 429, retryAfter: "30", timeout: 1100 * time.Millisecond, want: retryResult{Error: "context deadline exceeded; last attempt: http 429: rejected", Calls: 1, MatchesDeadline: true}},
		{name: "504 honors Retry-After", status: 504, retryAfter: "30", timeout: 1100 * time.Millisecond, want: retryResult{Error: "context deadline exceeded; last attempt: http 504: rejected", Calls: 1, MatchesDeadline: true}},
		{
			name: "401 with truncated error body", truncatedBody: true,
			want: retryResult{Error: "http 401: reading response body: unexpected EOF", APIError: &apiErrorResult{Status: 401, Code: codes.Unauthenticated, Header: http.Header{"Content-Length": {"100"}}}, Calls: 1},
		},
		{
			name: "canceled before response headers", cancelBeforeHeaders: true,
			want: retryResult{Error: "context canceled", Calls: 1, MatchesCanceled: true},
		},
		{
			name: "canceled while reading error body", cancelAfterHeaders: true,
			want: retryResult{Error: "http 401: reading response body: context canceled", APIError: &apiErrorResult{Status: 401, Code: codes.Unauthenticated, Header: http.Header{"Content-Length": {"100"}}}, Calls: 1, MatchesCanceled: true},
		},
		{
			name: "400 with connection reset while reading then success", status: 400, readErr: syscall.ECONNRESET,
			want: retryResult{Token: &IDToken{Value: "token"}, Calls: 2},
		},
		{
			name: "307 with connection reset while reading then success", status: 307, readErr: syscall.ECONNRESET,
			want: retryResult{Token: &IDToken{Value: "token"}, Calls: 2},
		},
		{
			name: "400 with body timeout", status: 400, readErr: context.DeadlineExceeded,
			want: retryResult{Error: "http 400: reading response body: context deadline exceeded", APIError: &apiErrorResult{Status: 400, Code: codes.InvalidArgument}, Calls: 1, MatchesDeadline: true},
		},
		{
			name: "400", status: 400,
			want: retryResult{Error: "http 400: rejected", APIError: &apiErrorResult{Status: 400, Code: codes.InvalidArgument, Body: []byte("rejected"), Cause: "invalid character 'r' looking for beginning of value"}, Calls: 1},
		},
		{
			name: "401", status: 401,
			want: retryResult{Error: "http 401: rejected", APIError: &apiErrorResult{Status: 401, Code: codes.Unauthenticated, Body: []byte("rejected"), Cause: "invalid character 'r' looking for beginning of value"}, Calls: 1},
		},
		{
			name: "403", status: 403,
			want: retryResult{Error: "http 403: rejected", APIError: &apiErrorResult{Status: 403, Code: codes.PermissionDenied, Body: []byte("rejected"), Cause: "invalid character 'r' looking for beginning of value"}, Calls: 1},
		},
		{
			name: "404", status: 404,
			want: retryResult{Error: "http 404: rejected", APIError: &apiErrorResult{Status: 404, Code: codes.NotFound, Body: []byte("rejected"), Cause: "invalid character 'r' looking for beginning of value"}, Calls: 1},
		},
		{
			name: "307", status: 307,
			want: retryResult{Error: "http 307: rejected", Calls: 1},
		},
		{
			name: "500", status: 500,
			want: retryResult{Error: "http 500: rejected", APIError: &apiErrorResult{Status: 500, Code: codes.Internal, Body: []byte("rejected"), Cause: "invalid character 'r' looking for beginning of value"}, Calls: 1},
		},
		{
			name: "503", status: 503,
			want: retryResult{Error: "http 503: rejected", APIError: &apiErrorResult{Status: 503, Code: codes.Unavailable, Body: []byte("rejected"), Cause: "invalid character 'r' looking for beginning of value"}, Calls: 1},
		},
		{
			name: "401 GitHub JSON body", status: 401, body: `{"message":"Bad credentials"}`,
			want: retryResult{Error: `http 401: {"message":"Bad credentials"}`, APIError: &apiErrorResult{Status: 401, Code: codes.Unauthenticated, Message: "Bad credentials", Body: []byte(`{"message":"Bad credentials"}`)}, Calls: 1},
		},
		{
			name: "502 HTML body", status: 502, body: "<html>Bad Gateway</html>",
			want: retryResult{Error: "http 502: <html>Bad Gateway</html>", APIError: &apiErrorResult{Status: 502, Code: codes.Internal, Body: []byte("<html>Bad Gateway</html>"), Cause: "invalid character '<' looking for beginning of value"}, Calls: 1},
		},
		{
			name: "401 Azure JSON body", status: 401, body: `{"message":"Access denied"}`, audience: "test-audience",
			want: retryResult{Error: `http 401: {"message":"Access denied"}`, APIError: &apiErrorResult{Status: 401, Code: codes.Unauthenticated, Message: "Access denied", Body: []byte(`{"message":"Access denied"}`)}, Calls: 1},
		},
		{
			name: "503 plain-text body", status: 503, body: "Service Unavailable", audience: "test-audience",
			want: retryResult{Error: "http 503: Service Unavailable", APIError: &apiErrorResult{Status: 503, Code: codes.Unavailable, Body: []byte("Service Unavailable"), Cause: "invalid character 'S' looking for beginning of value"}, Calls: 1},
		},
		{
			name: "error body longer than 4096 bytes", status: 401, body: strings.Repeat("x", 4096) + "discarded",
			want: retryResult{Error: "http 401: " + strings.Repeat("x", 4096), APIError: &apiErrorResult{Status: 401, Code: codes.Unauthenticated, Body: []byte(strings.Repeat("x", 4096)), Cause: "invalid character 'x' looking for beginning of value"}, Calls: 1},
		},
	}
	providers := []struct {
		name               string
		prefix             string
		requestErrorPrefix string
		method             string
		path               string
	}{
		{name: "github", prefix: "failed to request ID token from https://example.com/token?version=1: ", requestErrorPrefix: `Get "https://example.com/token?version=1": `, method: "GET", path: "/token"},
		{name: "azure", prefix: "failed to request ID token from Azure DevOps at \"https://dev.azure.com" + azureDevOpsTokenRequestURI + "\": ", requestErrorPrefix: `Post "https://dev.azure.com` + azureDevOpsTokenRequestURI + `": `, method: "POST", path: "/myorg/test-team-project-id/_apis/distributedtask/hubs/test-host-type/plans/test-plan-id/jobs/test-job-id/oidctoken"},
	}
	for _, tc := range cases {
		for _, providerCase := range providers {
			t.Run(tc.name+"/"+providerCase.name, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if tc.timeout != 0 {
					var timeoutCancel context.CancelFunc
					ctx, timeoutCancel = context.WithTimeout(ctx, tc.timeout)
					defer timeoutCancel()
				}
				calls := 0
				var transport http.RoundTripper = roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					if calls == 1 && tc.err != nil {
						return nil, tc.err
					}
					status, body := http.StatusOK, `{"value":"token","oidcToken":"token"}`
					if calls == 1 && tc.status != 0 {
						status, body = tc.status, tc.body
						if body == "" {
							body = "rejected"
						}
					}
					responseBody := io.NopCloser(strings.NewReader(body))
					if calls == 1 && tc.readErr != nil {
						responseBody = readFailureBody{err: tc.readErr}
					}
					header := make(http.Header)
					if tc.retryAfter != "" {
						header.Set("Retry-After", tc.retryAfter)
					}
					return &http.Response{StatusCode: status, Header: header, Body: responseBody, Request: req}, nil
				})
				if tc.truncatedBody || tc.cancelBeforeHeaders || tc.cancelAfterHeaders {
					transport = newHandlerTransport(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if tc.truncatedBody {
							conn, buf, err := http.NewResponseController(w).Hijack()
							if err != nil {
								t.Errorf("Hijack(): %v", err)
								return
							}
							defer conn.Close()
							// The body is shorter than its Content-Length, so reading it fails.
							if _, err := buf.WriteString("HTTP/1.1 401 Unauthorized\r\nContent-Length: 100\r\n\r\nBad cred"); err != nil {
								t.Errorf("writing response: %v", err)
							}
							if err := buf.Flush(); err != nil {
								t.Errorf("flushing response: %v", err)
							}
							return
						}
						if tc.cancelAfterHeaders {
							// Suppress the automatic Date header so the whole response is predictable.
							w.Header()["Date"] = nil
							w.Header().Set("Content-Length", "100")
							w.WriteHeader(http.StatusUnauthorized)
							if err := http.NewResponseController(w).Flush(); err != nil {
								t.Errorf("flushing response headers: %v", err)
							}
						} else {
							cancel()
						}
						// Fail instead of hanging if the request ignores cancellation.
						select {
						case <-r.Context().Done():
						case <-time.After(10 * time.Second):
							t.Errorf("request still open 10s after its context was canceled")
						}
					}))
				}
				client := &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					calls++
					resp, err := transport.RoundTrip(req)
					if tc.cancelAfterHeaders {
						cancel()
					}
					return resp, err
				})}
				provider := retryProviders(t, client)[providerCase.name]
				token, err := provider.IDToken(ctx, tc.audience)
				got := retryResult{Token: token, Calls: calls, MatchesCanceled: errors.Is(err, context.Canceled), MatchesDeadline: errors.Is(err, context.DeadlineExceeded)}
				if err != nil {
					got.Error = err.Error()
					var apiErr *apierr.APIError
					if errors.As(err, &apiErr) {
						got.APIError = &apiErrorResult{
							Text: apiErr.Error(), Status: apiErr.HTTPStatusCode(), Code: apiErr.Code(), Message: apiErr.Message(), Details: apiErr.Details(),
							Body: apiErr.HTTPBody(), Header: apiErr.HTTPHeader(), Method: apiErr.HTTPMethod(), Path: apiErr.HTTPPath(),
						}
						if apiErr.Unwrap() != nil {
							got.APIError.Cause = apiErr.Unwrap().Error()
						}
					}
				}
				want := tc.want
				if tc.cancelBeforeHeaders || tc.err != nil && want.Error != "" {
					want.Error = providerCase.requestErrorPrefix + want.Error
				}
				if want.Error != "" {
					want.Error = providerCase.prefix + want.Error
				}
				if want.APIError != nil {
					apiWant := *want.APIError
					apiWant.Text = "databricks-api error: " + apiWant.Message
					if apiWant.Header == nil {
						apiWant.Header = http.Header{}
					}
					apiWant.Method, apiWant.Path = providerCase.method, providerCase.path
					want.APIError = &apiWant
				}
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("IDToken() mismatch (-want +got):\n%s", diff)
				}
			})
		}
	}
}

func TestRequestIDToken_retryInterrupted(t *testing.T) {
	cases := []struct {
		name        string
		cancel      bool
		wantErr     error
		wantText    string
		wantElapsed time.Duration
	}{
		{name: "retry window expires", wantErr: context.DeadlineExceeded, wantText: "context deadline exceeded; last attempt: http 429: retry", wantElapsed: 5 * time.Minute},
		{name: "canceled during backoff", cancel: true, wantErr: context.Canceled, wantText: "context canceled; last attempt: http 429: retry", wantElapsed: 100 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				// Each synctest bubble's clock starts at midnight UTC on 2000-01-01.
				start := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				calls := 0
				client := &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					calls++
					if tc.cancel {
						timer := time.AfterFunc(100*time.Millisecond, cancel)
						t.Cleanup(func() { timer.Stop() })
					}
					body := io.NopCloser(strings.NewReader("retry"))
					return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"301"}}, Body: body, Request: req}, nil
				})}
				var token IDToken
				err := requestIDToken(ctx, client, http.MethodGet, "https://example.com/token", "token", &token)
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("requestIDToken() error = %v, want %v", err, tc.wantErr)
				}
				var apiErr *apierr.APIError
				if !errors.As(ops.LastError(err), &apiErr) || apiErr.HTTPStatusCode() != 429 {
					t.Errorf("ops.LastError(%v) = %v, want API error 429", err, ops.LastError(err))
				}
				got := struct {
					Token   IDToken
					Error   string
					Calls   int
					Elapsed time.Duration
				}{Token: token, Error: fmt.Sprint(err), Calls: calls, Elapsed: time.Since(start)}
				want := struct {
					Token   IDToken
					Error   string
					Calls   int
					Elapsed time.Duration
				}{Error: tc.wantText, Calls: 1, Elapsed: tc.wantElapsed}
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("requestIDToken() mismatch (-want +got):\n%s", diff)
				}
			})
		})
	}
}

func TestRequestIDToken_operationContextEnds(t *testing.T) {
	cases := []struct {
		name      string
		cancel    bool
		body      bool
		deadline  bool
		preEnd    bool
		wantErr   error
		wantText  string
		wantCalls int
	}{
		{name: "already canceled", cancel: true, preEnd: true, wantErr: context.Canceled, wantText: "context canceled"},
		{name: "already expired", deadline: true, preEnd: true, wantErr: context.DeadlineExceeded, wantText: "context deadline exceeded"},
		{name: "canceled during request", cancel: true, wantCalls: 1, wantErr: context.Canceled, wantText: `Get "https://example.com/token": context canceled`},
		{name: "deadline during request", deadline: true, wantCalls: 1, wantErr: context.DeadlineExceeded, wantText: `Get "https://example.com/token": context deadline exceeded`},
		{name: "canceled during 429 body", cancel: true, body: true, wantCalls: 1, wantErr: context.Canceled, wantText: "context canceled; last attempt: http 429: reading response body: context canceled"},
		{name: "deadline during 429 body", deadline: true, body: true, wantCalls: 1, wantErr: context.DeadlineExceeded, wantText: "context deadline exceeded; last attempt: http 429: reading response body: context deadline exceeded"},
		{name: "retry window ends during request", wantCalls: 1, wantErr: context.DeadlineExceeded, wantText: `Get "https://example.com/token": context deadline exceeded`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var ctx context.Context
				var cancel context.CancelFunc
				switch {
				case tc.deadline && tc.preEnd:
					ctx, cancel = context.WithDeadline(t.Context(), time.Time{})
				case tc.deadline:
					ctx, cancel = context.WithTimeout(t.Context(), 50*time.Millisecond)
				default:
					ctx, cancel = context.WithCancel(t.Context())
					if tc.preEnd {
						cancel()
					}
				}
				defer cancel()
				calls := 0
				client := &http.Client{Timeout: 6 * time.Minute, Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					calls++
					if tc.body {
						body := contextFailureBody{ctx: req.Context()}
						if tc.cancel {
							body.cancel = cancel
						}
						return &http.Response{StatusCode: 429, Header: make(http.Header), Body: body, Request: req}, nil
					}
					if tc.cancel {
						cancel()
					}
					<-req.Context().Done()
					return nil, req.Context().Err()
				})}
				var token IDToken
				err := requestIDToken(ctx, client, http.MethodGet, "https://example.com/token", "token", &token)
				got := struct {
					Token          IDToken
					Error          string
					MatchesContext bool
					Calls          int
				}{Token: token, Error: fmt.Sprint(err), MatchesContext: errors.Is(err, tc.wantErr), Calls: calls}
				want := struct {
					Token          IDToken
					Error          string
					MatchesContext bool
					Calls          int
				}{Error: tc.wantText, MatchesContext: true, Calls: tc.wantCalls}
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("requestIDToken() mismatch (-want +got):\n%s", diff)
				}
			})
		})
	}
}

func TestIDTokenProviders_nilClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if _, err := io.WriteString(w, `{"value":"token","oidcToken":"token"}`); err != nil {
			t.Errorf("writing token response: %v", err)
		}
	}))
	defer srv.Close()
	for k, v := range defaultEnv {
		t.Setenv(k, v)
	}
	t.Setenv("SYSTEM_TEAMFOUNDATIONCOLLECTIONURI", srv.URL)
	azure, err := NewAzureDevOpsIDTokenProvider(nil)
	if err != nil {
		t.Fatalf("NewAzureDevOpsIDTokenProvider(nil): %v", err)
	}
	providers := map[string]IDTokenProvider{
		"github": NewGithubIDTokenProvider(nil, srv.URL+"/token?version=1", "token"),
		"azure":  azure,
	}
	for name, provider := range providers {
		t.Run(name, func(t *testing.T) {
			got, err := provider.IDToken(context.Background(), "")
			if err != nil {
				t.Errorf("IDToken() error = %v, want nil", err)
			}
			if diff := cmp.Diff(&IDToken{Value: "token"}, got); diff != "" {
				t.Errorf("IDToken() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIDTokenProviders_clientTimeout(t *testing.T) {
	cases := []struct {
		name  string
		error string
	}{
		{name: "github", error: `failed to request ID token from https://example.com/token?version=1: Get "https://example.com/token?version=1": context deadline exceeded`},
		{name: "azure", error: `failed to request ID token from Azure DevOps at "https://dev.azure.com` + azureDevOpsTokenRequestURI + `": Post "https://dev.azure.com` + azureDevOpsTokenRequestURI + `": context deadline exceeded`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Timeout: 20 * time.Millisecond, Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				if calls == 1 {
					<-req.Context().Done()
					return nil, req.Context().Err()
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"value":"token","oidcToken":"token"}`)), Request: req}, nil
			})}
			provider := retryProviders(t, client)[tc.name]
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			token, err := provider.IDToken(ctx, "")
			got := struct {
				Token           *IDToken
				Error           string
				Calls           int
				ClientTimeout   time.Duration
				MatchesDeadline bool
			}{Token: token, Calls: calls, ClientTimeout: client.Timeout, MatchesDeadline: errors.Is(err, context.DeadlineExceeded)}
			if err != nil {
				// Go may add this suffix depending on which timeout timer fires first.
				got.Error = strings.TrimSuffix(err.Error(), " (Client.Timeout exceeded while awaiting headers)")
			}
			want := struct {
				Token           *IDToken
				Error           string
				Calls           int
				ClientTimeout   time.Duration
				MatchesDeadline bool
			}{Error: tc.error, Calls: 1, ClientTimeout: 20 * time.Millisecond, MatchesDeadline: true}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("IDToken() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
