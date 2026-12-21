package notion

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/rotisserie/eris"
)

var (
	ErrRetryElapsed  = errors.New("notion: retry-after max elapsed exceeded")
	ErrRetryAttempts = errors.New("notion: retry attempts exceeded")
)

// Keep the default below the server's WriteTimeout so a slow sync can return an error before the connection resets.
const defaultMaxElapsed = 20 * time.Second

type RetryConfig struct {
	MaxAttempts int
	MaxElapsed  time.Duration
	Transport   http.RoundTripper
	Logger      *slog.Logger
	Sleep       func(context.Context, time.Duration) error
}

func NewHTTPClient(cfg RetryConfig) *http.Client {
	return &http.Client{Transport: NewRetryAfterRoundTripper(cfg)}
}

func NewRetryAfterRoundTripper(cfg RetryConfig) http.RoundTripper {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 5
	}
	if cfg.MaxElapsed <= 0 {
		cfg.MaxElapsed = defaultMaxElapsed
	}
	if cfg.Transport == nil {
		cfg.Transport = http.DefaultTransport
	}
	if cfg.Sleep == nil {
		cfg.Sleep = sleepContext
	}
	return &retryAfterRoundTripper{cfg: cfg}
}

type retryAfterRoundTripper struct {
	cfg RetryConfig
}

func (rt *retryAfterRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	for attempt := 1; ; attempt++ {
		res, err := rt.cfg.Transport.RoundTrip(req)
		if err != nil {
			return nil, eris.Wrap(err, "notion: round trip")
		}
		if !shouldRetryStatus(res.StatusCode) {
			return res, nil
		}
		if attempt >= rt.cfg.MaxAttempts {
			discardAndClose(res.Body)
			return nil, eris.Wrap(ErrRetryAttempts, "notion: retry request")
		}

		wait := retryDelay(res, attempt)
		if rt.cfg.Logger != nil {
			rt.cfg.Logger.WarnContext(req.Context(), "notion: retrying request",
				"attempt", attempt,
				"notion_status", res.StatusCode,
				"retry_after_s", wait.Seconds(),
			)
		}
		discardAndClose(res.Body)

		// Notion rejects retries with a consumed body and a nonzero Content-Length.
		// http.NewRequest supplies GetBody for the bytes.Buffer, bytes.Reader and strings.Reader bodies used by notionapi.
		if req.Body != nil {
			if req.GetBody == nil {
				return res, nil
			}
			body, err := req.GetBody()
			if err != nil {
				return nil, eris.Wrap(err, "notion: rewind request body")
			}
			req.Body = body
		}

		if time.Since(start)+wait > rt.cfg.MaxElapsed {
			return nil, eris.Wrap(ErrRetryElapsed, "notion: retry request")
		}
		if err := rt.cfg.Sleep(req.Context(), wait); err != nil {
			return nil, eris.Wrap(err, "notion: sleep interrupted")
		}
	}
}

func shouldRetryStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// The cap is high enough to exhaust the sync retry budget and low enough to avoid overflow in time.Since(start)+wait.
const maxRetryDelay = 24 * time.Hour

// maxBackoffShift is the smallest shift that reaches the delay cap, so clamping the shift preserves the capped result.
const (
	backoffBase     = time.Second
	maxBackoffDelay = 5 * time.Second
	maxBackoffShift = 3
)

func retryDelay(res *http.Response, attempt int) time.Duration {
	if res != nil {
		if h := res.Header.Get("Retry-After"); h != "" {
			if sec, err := strconv.Atoi(h); err == nil && sec >= 0 {
				if sec > int(maxRetryDelay/time.Second) {
					return maxRetryDelay
				}
				return time.Duration(sec) * time.Second
			}
			if t, err := http.ParseTime(h); err == nil {
				if d := time.Until(t); d > 0 {
					return min(d, maxRetryDelay)
				}
			}
		}
		if res.StatusCode == http.StatusTooManyRequests {
			return time.Second
		}
	}
	attempt = max(attempt, 1)
	shift := min(attempt-1, maxBackoffShift)
	return min(backoffBase<<shift, maxBackoffDelay)
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func discardAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, body)
	_ = body.Close()
}
