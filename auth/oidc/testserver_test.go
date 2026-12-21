package oidc

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// testEndpoint is the one request that a test server accepts, and the
// response it sends back.
type testEndpoint struct {
	// method and requestURI are the method and the path and query that the
	// request must have.
	method     string
	requestURI string

	// wantHeader is every header that the request must have, leaving out
	// those that Go's HTTP client adds on its own. When nil, the headers
	// aren't checked.
	wantHeader map[string]string

	// wantForm is the form that the request body must encode. When nil, the
	// body isn't checked.
	wantForm url.Values

	status int

	// response is sent as JSON. A string is sent as is, and any other value
	// is marshaled.
	response any
}

// clientAddedHeaders are the request headers that Go's HTTP client sets by
// itself, which the code under test doesn't control.
var clientAddedHeaders = map[string]bool{
	"Accept-Encoding": true,
	"Content-Length":  true,
	"User-Agent":      true,
}

// newTestTransport starts a test server that serves e, as
// [newHandlerTransport] does. The test fails on a request that doesn't match e.
func newTestTransport(t *testing.T, e testEndpoint) http.RoundTripper {
	t.Helper()
	return newHandlerTransport(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != e.method || r.RequestURI != e.requestURI {
			t.Errorf("request = %s %s, want %s %s", r.Method, r.RequestURI, e.method, e.requestURI)
			http.NotFound(w, r)
			return
		}
		if e.wantHeader != nil {
			gotHeader := map[string]string{}
			for k := range r.Header {
				if !clientAddedHeaders[k] {
					gotHeader[k] = r.Header.Get(k)
				}
			}
			if diff := cmp.Diff(e.wantHeader, gotHeader); diff != "" {
				t.Errorf("request header mismatch (-want +got):\n%s", diff)
			}
		}
		if e.wantForm != nil {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("reading request body: %v", err)
			}
			if got, want := string(body), e.wantForm.Encode(); got != want {
				t.Errorf("request body = %q, want %q", got, want)
			}
		}

		var response []byte
		switch v := e.response.(type) {
		case nil:
		case string:
			response = []byte(v)
		default:
			var err error
			if response, err = json.Marshal(v); err != nil {
				t.Errorf("marshaling response: %v", err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(e.status)
		if _, err := w.Write(response); err != nil {
			t.Errorf("writing response: %v", err)
		}
	}))
}

// newHandlerTransport starts a test server with handler, and returns a
// transport that sends every request to it, whatever the scheme and host of
// its URL. So tests keep fixed URLs, such as a token endpoint that is also the
// expected audience.
func newHandlerTransport(t *testing.T, handler http.Handler) http.RoundTripper {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	srvURL, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", srv.URL, err)
	}
	return roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		r = r.Clone(r.Context())
		r.URL.Scheme = srvURL.Scheme
		r.URL.Host = srvURL.Host
		return srv.Client().Transport.RoundTrip(r)
	})
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
