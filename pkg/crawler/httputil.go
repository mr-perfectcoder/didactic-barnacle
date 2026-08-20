package crawler

import (
	"context"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"time"
)

const (
	DefaultUserAgent = "poc-hire-crawler/1.0 (+https://github.com/ashishranjan/poc-hire; recruiter-bot)"
	MaxRetries       = 3
	InitialBackoff   = 500 * time.Millisecond
)

// ResilientDo executes an HTTP request with exponential backoff and retry on transient errors.
func ResilientDo(ctx context.Context, client *http.Client, req *http.Request) (*http.Response, error) {
	if client == nil {
		client = http.DefaultClient
	}

	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", DefaultUserAgent)
	}

	var lastErr error

	for attempt := 0; attempt <= MaxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		if attempt > 0 {
			backoff := time.Duration(float64(InitialBackoff) * math.Pow(2, float64(attempt-1)))
			jitter := time.Duration(rand.Int63n(int64(backoff / 2)))
			sleepDuration := backoff + jitter

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(sleepDuration):
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("http request attempt %d failed: %w", attempt+1, err)
			continue
		}

		// Retry on transient HTTP status codes
		if isRetryableStatusCode(resp.StatusCode) && attempt < MaxRetries {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			lastErr = fmt.Errorf("transient status code %d on attempt %d", resp.StatusCode, attempt+1)
			continue
		}

		return resp, nil
	}

	return nil, fmt.Errorf("request failed after %d attempts: %w", MaxRetries+1, lastErr)
}

func isRetryableStatusCode(code int) bool {
	return code == http.StatusTooManyRequests || // 429
		code == http.StatusInternalServerError || // 500
		code == http.StatusBadGateway || // 502
		code == http.StatusServiceUnavailable || // 503
		code == http.StatusGatewayTimeout // 504
}
