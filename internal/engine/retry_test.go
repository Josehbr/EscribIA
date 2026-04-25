package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Josehbr/EscribIA/internal/provider"
	"github.com/stretchr/testify/assert"
)

func TestDefaultRetryConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultRetryConfig()
	assert.Equal(t, 3, cfg.MaxRetries)
	assert.Equal(t, 1*time.Second, cfg.BaseDelay)
	assert.Equal(t, 30*time.Second, cfg.MaxDelay)
	assert.False(t, cfg.Retry4xx)
}

func TestWithRetrySuccessFirstTry(t *testing.T) {
	t.Parallel()
	callCount := 0
	err := WithRetry(context.Background(), DefaultRetryConfig(), func() error {
		callCount++
		return nil
	})
	assert.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

func TestWithRetrySuccessAfterRetries(t *testing.T) {
	t.Parallel()
	callCount := 0
	err := WithRetry(context.Background(), RetryConfig{
		MaxRetries: 3,
		BaseDelay:  10 * time.Millisecond,
		MaxDelay:   100 * time.Millisecond,
	}, func() error {
		callCount++
		if callCount < 3 {
			return errors.New("server error temporario")
		}
		return nil
	})
	assert.NoError(t, err)
	assert.Equal(t, 3, callCount)
}

func TestWithRetryExhausted(t *testing.T) {
	t.Parallel()
	callCount := 0
	err := WithRetry(context.Background(), RetryConfig{
		MaxRetries: 2,
		BaseDelay:  10 * time.Millisecond,
		MaxDelay:   100 * time.Millisecond,
	}, func() error {
		callCount++
		return errors.New("server error temporario")
	})
	assert.Error(t, err)
	assert.Equal(t, 3, callCount) // initial + 2 retries
}

func TestWithRetryContextCancellation(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := WithRetry(ctx, DefaultRetryConfig(), func() error {
		return errors.New("some error")
	})
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

func TestWithRetryNoRetryOnAuthError(t *testing.T) {
	t.Parallel()
	callCount := 0
	err := WithRetry(context.Background(), DefaultRetryConfig(), func() error {
		callCount++
		return &provider.HTTPStatusError{StatusCode: 401, Body: "unauthorized"}
	})
	assert.Error(t, err)
	assert.Equal(t, 1, callCount)
}

func TestWithRetryNoRetryOnClientError(t *testing.T) {
	t.Parallel()
	callCount := 0
	err := WithRetry(context.Background(), DefaultRetryConfig(), func() error {
		callCount++
		return &provider.HTTPStatusError{StatusCode: 404, Body: "not found"}
	})
	assert.Error(t, err)
	assert.Equal(t, 1, callCount)
}

func TestWithRetryClientErrorWithRetry4xx(t *testing.T) {
	t.Parallel()
	callCount := 0
	err := WithRetry(context.Background(), RetryConfig{
		MaxRetries: 2,
		BaseDelay:  10 * time.Millisecond,
		MaxDelay:   100 * time.Millisecond,
		Retry4xx:   true,
	}, func() error {
		callCount++
		return &provider.HTTPStatusError{StatusCode: 404, Body: "not found"}
	})
	assert.Error(t, err)
	assert.Equal(t, 3, callCount)
}

func TestCalculateBackoff(t *testing.T) {
	t.Parallel()
	base := 100 * time.Millisecond
	max := 1 * time.Second

	d0 := calculateBackoff(0, base, max)
	assert.True(t, d0 >= 100*time.Millisecond)
	assert.True(t, d0 < 200*time.Millisecond)

	d1 := calculateBackoff(1, base, max)
	assert.True(t, d1 >= 200*time.Millisecond)

	d3 := calculateBackoff(3, base, max)
	assert.True(t, d3 >= 800*time.Millisecond)
	assert.True(t, d3 <= max+time.Second)
}

// TestHTTPErrorClassification unifica TestIsClientError, TestIsAuthError, TestIsRateLimited
// e suas duplicatas *HTTPStatusError em um único test table-driven.
func TestHTTPErrorClassification(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		err           error
		wantClient    bool
		wantAuth      bool
		wantRateLimit bool
	}{
		{"nil error", nil, false, false, false},
		{"plain error", errors.New("timeout"), false, false, false},
		{"400 bad request", &provider.HTTPStatusError{StatusCode: 400}, true, false, false},
		{"401 unauthorized", &provider.HTTPStatusError{StatusCode: 401}, true, true, false},
		{"403 forbidden", &provider.HTTPStatusError{StatusCode: 403}, true, true, false},
		{"404 not found", &provider.HTTPStatusError{StatusCode: 404}, true, false, false},
		{"422 unprocessable", &provider.HTTPStatusError{StatusCode: 422}, true, false, false},
		{"429 rate limit", &provider.HTTPStatusError{StatusCode: 429}, true, false, true},
		{"499 client other", &provider.HTTPStatusError{StatusCode: 499}, true, false, false},
		{"500 server error", &provider.HTTPStatusError{StatusCode: 500}, false, false, false},
		{"plain string with 401", errors.New("api error 401"), false, false, false},
		{"plain string timeout", errors.New("timeout after 4000ms"), false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.wantClient, isClientError(tt.err), "isClientError")
			assert.Equal(t, tt.wantAuth, isAuthError(tt.err), "isAuthError")
			assert.Equal(t, tt.wantRateLimit, IsRateLimited(tt.err), "IsRateLimited")
		})
	}
}

func TestHTTPStatusFromError(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 0, HTTPStatusFromError(nil))
	assert.Equal(t, 404, HTTPStatusFromError(&provider.HTTPStatusError{StatusCode: 404}))
	assert.Equal(t, 500, HTTPStatusFromError(&provider.HTTPStatusError{StatusCode: 500}))
	assert.Equal(t, 422, HTTPStatusFromError(&provider.HTTPStatusError{StatusCode: 422, Body: "unprocessable"}))
	assert.Equal(t, 0, HTTPStatusFromError(errors.New("api error 404")))
}

func TestCalculateBackoffCap(t *testing.T) {
	t.Parallel()
	base := 100 * time.Millisecond
	max := 500 * time.Millisecond

	d := calculateBackoff(4, base, max)
	assert.True(t, d >= max, "delay deve ser pelo menos o maxDelay")
	assert.True(t, d <= max+max/2, "delay não deve exceder maxDelay + 50%% de jitter")
}

func TestWithRetryJitterIsRandom(t *testing.T) {
	t.Parallel()
	base := 10 * time.Millisecond
	max := 200 * time.Millisecond

	delays := make(map[time.Duration]bool)
	for i := 0; i < 20; i++ {
		d := calculateBackoff(0, base, max)
		delays[d] = true
	}
	assert.Greater(t, len(delays), 1, "jitter deve produzir delays variados")
}

func TestWithRetryContextCancelledDuringSleep(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())

	callCount := 0
	err := WithRetry(ctx, RetryConfig{
		MaxRetries: 3,
		BaseDelay:  5 * time.Second,
		MaxDelay:   10 * time.Second,
	}, func() error {
		callCount++
		go func() { time.Sleep(10 * time.Millisecond); cancel() }()
		return errors.New("server error temporario")
	})

	assert.Equal(t, context.Canceled, err)
	assert.Equal(t, 1, callCount, "deve chamar fn apenas uma vez antes do cancel")
}
