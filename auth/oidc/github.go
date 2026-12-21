package oidc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// NewGithubIDTokenProvider returns a new IDTokenProvider that retrieves an IDToken
// from the Github Actions environment. This IDTokenProvider is only valid when
// running in Github Actions with OIDC enabled.
//
// Requests retry HTTP 429 and 504 responses and transient network errors for
// up to five minutes, subject to the context. Each attempt is limited to 60
// seconds when client is nil or its Timeout is 0. A nil client sends with Go's
// default transport. client isn't modified.
func NewGithubIDTokenProvider(client *http.Client, actionsIDTokenRequestURL, actionsIDTokenRequestToken string) IDTokenProvider {
	return &githubIDTokenProvider{
		actionsIDTokenRequestURL:   actionsIDTokenRequestURL,
		actionsIDTokenRequestToken: actionsIDTokenRequestToken,
		refreshClient:              client,
	}
}

// githubIDTokenProvider retrieves JWT Tokens from Github Actions.
type githubIDTokenProvider struct {
	actionsIDTokenRequestURL   string
	actionsIDTokenRequestToken string
	refreshClient              *http.Client
}

// IDToken returns a JWT Token for the specified audience. It will return
// an error if not running in GitHub Actions.
func (g *githubIDTokenProvider) IDToken(ctx context.Context, audience string) (*IDToken, error) {
	if g.actionsIDTokenRequestURL == "" {
		return nil, errors.New("missing ActionsIDTokenRequestURL")
	}
	if g.actionsIDTokenRequestToken == "" {
		return nil, errors.New("missing ActionsIDTokenRequestToken")
	}

	requestUrl := g.actionsIDTokenRequestURL
	if audience != "" {
		requestUrl = fmt.Sprintf("%s&audience=%s", requestUrl, audience)
	}
	token, err := g.fetchIDToken(ctx, requestUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to request ID token from %s: %w", g.actionsIDTokenRequestURL, err)
	}
	return token, nil
}

// fetchIDToken sends the ID token request and decodes the response.
func (g *githubIDTokenProvider) fetchIDToken(ctx context.Context, requestURL string) (*IDToken, error) {
	var token IDToken
	if err := requestIDToken(ctx, g.refreshClient, http.MethodGet, requestURL, g.actionsIDTokenRequestToken, &token); err != nil {
		return nil, err
	}
	return &token, nil
}
