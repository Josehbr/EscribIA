package engine

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/Josehbr/EscribIA/internal/provider"
)

// RetryConfig define os parametros de retry
type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	Retry4xx   bool // Se true, retry tambem em erros 4xx (exceto 401/403)
}

// DefaultRetryConfig returns RetryConfig{MaxRetries:3, BaseDelay:1s, MaxDelay:30s, Retry4xx:false}.
// Example: err := WithRetry(ctx, DefaultRetryConfig(), func() error { return callAPI() })
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  1 * time.Second,
		MaxDelay:   30 * time.Second,
		Retry4xx:   false,
	}
}

// WithRetry executes fn with exponential backoff + jitter, retrying up to cfg.MaxRetries times.
// Stops early on context cancellation, auth errors (401/403), and 4xx errors when Retry4xx is false.
// Example: err := WithRetry(ctx, DefaultRetryConfig(), func() error { _, err := prov.CreateStream(ctx, p); return err })
func WithRetry(ctx context.Context, cfg RetryConfig, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
		if err := fn(); err != nil {
			lastErr = err

			// Nao retry em erros de contexto (cancelamento)
			if ctx.Err() != nil {
				return ctx.Err()
			}

			// Nao retry em erros 401/403 (autenticacao)
			if isAuthError(err) {
				return err
			}

			// Nao retry em erros 4xx (cliente) se Retry4xx == false
			if isClientError(err) && !cfg.Retry4xx {
				return err
			}

			// Ultima tentativa — nao espera
			if attempt == cfg.MaxRetries {
				break
			}

			delay := calculateBackoff(attempt, cfg.BaseDelay, cfg.MaxDelay)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				continue
			}
		} else {
			return nil
		}
	}

	return fmt.Errorf("failed after %d retries: %w", cfg.MaxRetries, lastErr)
}

// calculateBackoff calcula delay com backoff exponencial + jitter aleatorio
func calculateBackoff(attempt int, baseDelay, maxDelay time.Duration) time.Duration {
	delay := baseDelay * (1 << attempt)
	if delay > maxDelay {
		delay = maxDelay
	}
	// Jitter aleatorio entre 0% e +50% — evita thundering herd
	jitter := time.Duration(float64(delay) * rand.Float64() * 0.5)
	return delay + jitter
}

// isClientError verifica se o erro e um erro 4xx
func isClientError(err error) bool {
	if err == nil {
		return false
	}
	var he *provider.HTTPStatusError
	if errors.As(err, &he) {
		return he.StatusCode >= 400 && he.StatusCode < 500
	}
	return false
}

// isAuthError verifica se e erro 401 ou 403
func isAuthError(err error) bool {
	if err == nil {
		return false
	}
	var he *provider.HTTPStatusError
	if errors.As(err, &he) {
		return he.StatusCode == 401 || he.StatusCode == 403
	}
	return false
}

// IsRateLimited reports whether err is an HTTP 429 Too Many Requests response.
// Example: if IsRateLimited(err) { time.Sleep(backoff) }
func IsRateLimited(err error) bool {
	if err == nil {
		return false
	}
	var he *provider.HTTPStatusError
	if errors.As(err, &he) {
		return he.StatusCode == 429
	}
	return false
}

// HTTPStatusFromError extracts the HTTP status code from an HTTPStatusError, or 0 if not applicable.
// Example: code := HTTPStatusFromError(err) // → 404 or 0 for non-HTTP errors
func HTTPStatusFromError(err error) int {
	if err == nil {
		return 0
	}
	var he *provider.HTTPStatusError
	if errors.As(err, &he) {
		return he.StatusCode
	}
	return 0
}
