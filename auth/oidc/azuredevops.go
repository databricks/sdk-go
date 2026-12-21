package oidc

import (
	"context"
	"fmt"
	"net/http"
	"os"
)

var (
	errMissingAccessToken = fmt.Errorf("SYSTEM_ACCESSTOKEN env var not found, " +
		"if calling from Azure DevOps Pipeline, please set this env var following " +
		"https://learn.microsoft.com/en-us/azure/devops/pipelines/build/variables?view=azure-devops&tabs=yaml#systemaccesstoken")

	errNotCallingFromAzureDevOps = fmt.Errorf("not calling from Azure DevOps Pipeline")
)

// NewAzureDevOpsIDTokenProvider returns a new IDTokenProvider that retrieves an
// IDToken from an Azure DevOps environment.
//
// This IDTokenProvider is only valid when running in Azure DevOps Pipelines.
//
// Requests retry HTTP 429 and 504 responses and transient network errors for
// up to five minutes, subject to the context. Each attempt is limited to 60
// seconds when client is nil or its Timeout is 0. A nil client sends with Go's
// default transport. client isn't modified.
func NewAzureDevOpsIDTokenProvider(client *http.Client) (IDTokenProvider, error) {
	ts := &azureDevOpsIDTokenProvider{Client: client}

	// Environment variable SYSTEM_ACCESSTOKEN is treated differently from
	// other environment variables because it is controlled by users within
	// their Azure DevOps Pipelines.
	if v := os.Getenv("SYSTEM_ACCESSTOKEN"); v != "" {
		ts.AccessToken = v
	} else {
		return nil, errMissingAccessToken
	}

	// Environment variables that should always be set when calling from an
	// Azure DevOps Pipeline.
	if err := setFromAzureDevOpsEnv(&ts.TeamFoundationCollectionURI, "SYSTEM_TEAMFOUNDATIONCOLLECTIONURI"); err != nil {
		return nil, err
	}
	if err := setFromAzureDevOpsEnv(&ts.PlanID, "SYSTEM_PLANID"); err != nil {
		return nil, err
	}
	if err := setFromAzureDevOpsEnv(&ts.JobID, "SYSTEM_JOBID"); err != nil {
		return nil, err
	}
	if err := setFromAzureDevOpsEnv(&ts.TeamProjectID, "SYSTEM_TEAMPROJECTID"); err != nil {
		return nil, err
	}
	if err := setFromAzureDevOpsEnv(&ts.HostType, "SYSTEM_HOSTTYPE"); err != nil {
		return nil, err
	}

	return ts, nil
}

func setFromAzureDevOpsEnv(s *string, envVar string) error {
	v := os.Getenv(envVar)
	if v == "" {
		return fmt.Errorf("%w: missing env var %s", errNotCallingFromAzureDevOps, envVar)
	}
	*s = v
	return nil
}

// azureDevOpsIDTokenProvider retrieves JWT Tokens from Azure DevOps Pipelines.
type azureDevOpsIDTokenProvider struct {
	Client                      *http.Client
	AccessToken                 string
	TeamFoundationCollectionURI string
	PlanID                      string
	JobID                       string
	TeamProjectID               string
	HostType                    string
}

// IDToken returns a JWT Token for the specified audience. For Azure DevOps OIDC,
// the audience parameter is ignored as Azure DevOps tokens always use "api://AzureADTokenExchange".
// It will return an error if not running in Azure DevOps Pipelines.
func (a *azureDevOpsIDTokenProvider) IDToken(ctx context.Context, audience string) (*IDToken, error) {
	// Azure DevOps OIDC endpoint format
	// Reference: https://learn.microsoft.com/en-us/rest/api/azure/devops/distributedtask/oidctoken/create?view=azure-devops-rest-7.1
	// Use azureDevOpsHostType to determine the hub name dynamically (e.g., "build", "release", etc.)
	requestUrl := fmt.Sprintf("%s/%s/_apis/distributedtask/hubs/%s/plans/%s/jobs/%s/oidctoken?api-version=7.2-preview.1",
		a.TeamFoundationCollectionURI,
		a.TeamProjectID,
		a.HostType,
		a.PlanID,
		a.JobID,
	)

	oidcToken, err := a.fetchOIDCToken(ctx, requestUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to request ID token from Azure DevOps at %q: %w", requestUrl, err)
	}
	if oidcToken == "" {
		return nil, fmt.Errorf("empty OIDC token received from Azure DevOps")
	}

	return &IDToken{Value: oidcToken}, nil
}

// fetchOIDCToken sends the ID token request and returns its token.
func (a *azureDevOpsIDTokenProvider) fetchOIDCToken(ctx context.Context, requestURL string) (string, error) {
	var response struct {
		OIDCToken string `json:"oidcToken"`
	}
	if err := requestIDToken(ctx, a.Client, http.MethodPost, requestURL, a.AccessToken, &response); err != nil {
		return "", err
	}
	return response.OIDCToken, nil
}
