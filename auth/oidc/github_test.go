package oidc

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGithubIDTokenProvider(t *testing.T) {
	testCases := []struct {
		desc              string
		tokenRequestUrl   string
		tokenRequestToken string
		audience          string
		endpoint          *testEndpoint
		wantToken         *IDToken
		wantErr           string
	}{
		{
			desc:              "missing request token url",
			tokenRequestToken: "token-1337",
			wantErr:           "missing ActionsIDTokenRequestURL",
		},
		{
			desc:            "missing request token token",
			tokenRequestUrl: "http://endpoint.com/test?version=1",
			wantErr:         "missing ActionsIDTokenRequestToken",
		},
		{
			desc:              "error getting token",
			tokenRequestToken: "token-1337",
			tokenRequestUrl:   "http://endpoint.com/test?version=1",
			endpoint: &testEndpoint{
				method:     http.MethodGet,
				requestURI: "/test?version=1",
				status:     http.StatusInternalServerError,
				wantHeader: map[string]string{
					"Authorization": "Bearer token-1337",
					"Accept":        "application/json",
				},
			},
			wantErr: "failed to request ID token from http://endpoint.com/test?version=1: http 500: ",
		},
		{
			desc:              "success",
			tokenRequestToken: "token-1337",
			tokenRequestUrl:   "http://endpoint.com/test?version=1",
			endpoint: &testEndpoint{
				method:     http.MethodGet,
				requestURI: "/test?version=1",
				status:     http.StatusOK,
				wantHeader: map[string]string{
					"Authorization": "Bearer token-1337",
					"Accept":        "application/json",
				},
				response: `{"value": "id-token-42"}`,
			},
			wantToken: &IDToken{
				Value: "id-token-42",
			},
		},
		{
			desc:              "empty response body",
			tokenRequestToken: "token-1337",
			tokenRequestUrl:   "http://endpoint.com/test?version=1",
			endpoint: &testEndpoint{
				method:     http.MethodGet,
				requestURI: "/test?version=1",
				status:     http.StatusOK,
				wantHeader: map[string]string{
					"Authorization": "Bearer token-1337",
					"Accept":        "application/json",
				},
			},
			wantToken: &IDToken{},
		},
		{
			desc:              "data after the token",
			tokenRequestToken: "token-1337",
			tokenRequestUrl:   "http://endpoint.com/test?version=1",
			endpoint: &testEndpoint{
				method:     http.MethodGet,
				requestURI: "/test?version=1",
				status:     http.StatusOK,
				wantHeader: map[string]string{
					"Authorization": "Bearer token-1337",
					"Accept":        "application/json",
				},
				response: `{"value": "id-token-42"}garbage`,
			},
			wantErr: "failed to request ID token from http://endpoint.com/test?version=1: decoding response: invalid character 'g' after top-level value",
		},
		{
			desc:              "success with audience",
			tokenRequestToken: "token-1337",
			tokenRequestUrl:   "http://endpoint.com/test?version=1",
			audience:          "https://host.com/oidc/v1/token",
			endpoint: &testEndpoint{
				method:     http.MethodGet,
				requestURI: "/test?version=1&audience=https://host.com/oidc/v1/token",
				status:     http.StatusOK,
				wantHeader: map[string]string{
					"Authorization": "Bearer token-1337",
					"Accept":        "application/json",
				},
				response: `{"value": "id-token-42"}`,
			},
			wantToken: &IDToken{
				Value: "id-token-42",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			var cli *http.Client
			if tc.endpoint != nil {
				cli = &http.Client{Transport: newTestTransport(t, *tc.endpoint)}
			}
			p := NewGithubIDTokenProvider(cli, tc.tokenRequestUrl, tc.tokenRequestToken)
			token, err := p.IDToken(context.Background(), tc.audience)
			got := struct {
				Token *IDToken
				Error string
			}{Token: token}
			if err != nil {
				got.Error = err.Error()
			}
			want := struct {
				Token *IDToken
				Error string
			}{Token: tc.wantToken, Error: tc.wantErr}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("IDToken() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
