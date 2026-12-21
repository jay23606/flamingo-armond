package ping

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"golang.org/x/time/rate"

	"backend/internal/repository"
)

type Handler struct {
	repo  repository.PingRecordRepository
	token string
}

// The empty-token guard provides defense in depth alongside startup validation.
func New(repo repository.PingRecordRepository, token string) *Handler {
	if token == "" {
		panic("ping.New: token must not be empty")
	}
	return &Handler{repo: repo, token: token}
}

func internalError(c *echo.Context, msg string, err error) error {
	slog.ErrorContext(c.Request().Context(), msg, "err", err)
	return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func (h *Handler) Handle(c *echo.Context) error {
	tokenBytes := []byte(h.token)
	authHeader := c.Request().Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")
	// Constant-time compare to prevent timing oracle attacks.
	if subtle.ConstantTimeCompare([]byte(token), tokenBytes) != 1 {
		slog.WarnContext(c.Request().Context(), "ping: unauthorized",
			"remote_ip", c.RealIP(),
		)
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	inserted, err := h.repo.Touch(c.Request().Context())
	if err != nil {
		return internalError(c, "ping: touch failed", err)
	}
	action := "updated"
	if inserted {
		action = "created"
	}
	return c.JSON(http.StatusOK, map[string]any{"action": action, "count": 1})
}

func (h *Handler) RateLimiter() echo.MiddlewareFunc {
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:      float64(rate.Limit(1)),
				Burst:     5,
				ExpiresIn: 3 * time.Minute,
			},
		),
		IdentifierExtractor: func(c *echo.Context) (string, error) {
			return c.RealIP(), nil
		},
		ErrorHandler: func(c *echo.Context, err error) error {
			slog.WarnContext(c.Request().Context(), "ping: rate limiter extractor error", "err", err)
			return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
		},
		DenyHandler: func(c *echo.Context, identifier string, err error) error {
			slog.WarnContext(c.Request().Context(), "ping: rate limit exceeded", "ip", identifier)
			return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
		},
	})
}
