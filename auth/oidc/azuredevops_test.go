package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// azureDevOpsTokenRequestURI is the path and query of the ID token request
// for the pipeline that defaultEnv describes.
const azureDevOpsTokenRequestURI = "/myorg/test-team-project-id/_apis/distributedtask/hubs/test-host-type/plans/test-plan-id/jobs/test-job-id/oidctoken?api-version=7.2-preview.1"

// defaultEnv is the default environment variables that must be set to
// successfully create an Azure DevOps ID token source.
var defaultEnv = map[string]string{
	"SYSTEM_ACCESSTOKEN":                 "test-access-token",
	"SYSTEM_TEAMFOUNDATIONCOLLECTIONURI": "https://dev.azure.com/myorg",
	"SYSTEM_PLANID":                      "test-plan-id",
	"SYSTEM_JOBID":                       "test-job-id",
	"SYSTEM_TEAMPROJECTID":               "test-team-project-id",
	"SYSTEM_HOSTTYPE":                    "test-host-type",
}

func TestNewAzureDevOpsIDTokenProvider_success(t *testing.T) {
	for k, v := range defaultEnv {
		t.Setenv(k, v)
	}

	want := &azureDevOpsIDTokenProvider{
		AccessToken:                 "test-access-token",
		TeamFoundationCollectionURI: "https://dev.azure.com/myorg",
		PlanID:                      "test-plan-id",
		JobID:                       "test-job-id",
		TeamProjectID:               "test-team-project-id",
		HostType:                    "test-host-type",
	}

	got, gotErr := NewAzureDevOpsIDTokenProvider(nil)
	if gotErr != nil {
		t.Fatalf("NewAzureDevOpsIDTokenProvider() want no error, got error: %v", gotErr)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewAzureDevOpsIDTokenProvider() mismatch (-want +got):\n%s", diff)
	}
}

func TestNewAzureDevOpsIDTokenProvider_missingEnv(t *testing.T) {
	// Guarantee that the tests are run in a deterministic order.
	sortedKeys := make([]string, 0, len(defaultEnv))
	for k := range defaultEnv {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)

	for _, env := range sortedKeys {
		t.Run(fmt.Sprintf("missing %s", env), func(t *testing.T) {
			// Set all env vars except the missing one.
			for k, v := range defaultEnv {
				if k != env {
					t.Setenv(k, v)
				}
			}

			wantErr := errNotCallingFromAzureDevOps
			if env == "SYSTEM_ACCESSTOKEN" {
				wantErr = errMissingAccessToken
			}

			got, gotErr := NewAzureDevOpsIDTokenProvider(nil)

			if !errors.Is(gotErr, wantErr) {
				t.Fatalf("NewAzureDevOpsIDTokenProvider() want error %v, got %v", wantErr, gotErr)
			}
			if got != nil {
				t.Errorf("NewAzureDevOpsIDTokenProvider() want nil, got %v", got)
			}
		})
	}
}

func TestNewAzureDevOpsIDTokenProvider_IDToken(t *testing.T) {
	// Set up default environment variables for all test cases.
	for k, v := range defaultEnv {
		t.Setenv(k, v)
	}

	testCases := []struct {
		desc     string
		endpoint testEndpoint
		want     *IDToken
		wantErr  string
	}{
		{
			desc: "server error response",
			endpoint: testEndpoint{
				method:     http.MethodPost,
				requestURI: azureDevOpsTokenRequestURI,
				status:     http.StatusInternalServerError,
				wantHeader: map[string]string{
					"Authorization": "Bearer test-access-token",
					"Accept":        "application/json",
				},
			},
			wantErr: "failed to request ID token from Azure DevOps at \"https://dev.azure.com" + azureDevOpsTokenRequestURI + "\": http 500: ",
		},
		{
			desc: "success",
			endpoint: testEndpoint{
				method:     http.MethodPost,
				requestURI: azureDevOpsTokenRequestURI,
				status:     http.StatusOK,
				wantHeader: map[string]string{
					"Authorization": "Bearer test-access-token",
					"Accept":        "application/json",
				},
				response: `{"oidcToken": "azure-devops-id-token-42"}`,
			},
			want: &IDToken{
				Value: "azure-devops-id-token-42",
			},
		},
		{
			desc: "empty response body",
			endpoint: testEndpoint{
				method:     http.MethodPost,
				requestURI: azureDevOpsTokenRequestURI,
				status:     http.StatusOK,
				wantHeader: map[string]string{
					"Authorization": "Bearer test-access-token",
					"Accept":        "application/json",
				},
			},
			wantErr: "empty OIDC token received from Azure DevOps",
		},
		{
			desc: "empty oidc token in response",
			endpoint: testEndpoint{
				method:     http.MethodPost,
				requestURI: azureDevOpsTokenRequestURI,
				status:     http.StatusOK,
				wantHeader: map[string]string{
					"Authorization": "Bearer test-access-token",
					"Accept":        "application/json",
				},
				response: `{"oidcToken": ""}`,
			},
			wantErr: "empty OIDC token received from Azure DevOps",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			client := &http.Client{Transport: newTestTransport(t, tc.endpoint)}

			TokenProvider, err := NewAzureDevOpsIDTokenProvider(client)
			if err != nil {
				t.Fatalf("NewAzureDevOpsIDTokenProvider() failed: %v", err)
			}

			token, err := TokenProvider.IDToken(context.Background(), "test-audience")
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
			}{Token: tc.want, Error: tc.wantErr}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("IDToken() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
