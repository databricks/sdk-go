package oidc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/databricks/sdk-go/core/apiretry"
	"github.com/databricks/sdk-go/core/ops"
)

const idTokenRetryTimeout = 5 * time.Minute

// requestIDToken retries transient failures within the retry window. Each attempt
// uses the caller's client timeout, or the default if the client has none.
func requestIDToken(ctx context.Context, client *http.Client, method, requestURL, bearerToken string, out any) error {
	client = idTokenHTTPClient(client)
	return ops.Execute(ctx, func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return requestIDTokenOnce(ctx, client, method, requestURL, bearerToken, out)
	}, ops.WithTimeout(idTokenRetryTimeout), ops.WithRetrier(func() ops.Retrier {
		return apiretry.NewRetrier(
			ops.BackoffPolicy{Initial: time.Second, Maximum: 10 * time.Second},
			apiretry.RetrierConfig{StatusCodes: []int{http.StatusTooManyRequests, http.StatusGatewayTimeout}},
		)
	}))
}

func requestIDTokenOnce(ctx context.Context, client *http.Client, method, requestURL, bearerToken string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, requestURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+bearerToken)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return newResponseError(ctx, resp)
	}
	// Reading the whole body rejects data after the JSON token.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}
	if len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}
