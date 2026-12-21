package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

const RequestIDHeader = "X-Request-ID"

// Limit incoming request IDs to prevent log injection.
const maxRequestIDLen = 128

type requestIDKey struct{}

func RequestIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey{}).(string)
	return v
}

func generateRequestID() string {
	id, err := uuid.NewV7()
	if err != nil {
		slog.Error("request_id: uuid.NewV7 failed; using timestamp fallback", "err", err)
		return fmt.Sprintf("fallback-%d", time.Now().UnixNano())
	}
	return id.String()
}

func RequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			incoming := c.Request().Header.Get(RequestIDHeader)

			var id string
			rejected := incoming != "" && len(incoming) > maxRequestIDLen
			if incoming != "" && !rejected {
				id = incoming
			} else {
				id = generateRequestID()
			}

			ctx := context.WithValue(c.Request().Context(), requestIDKey{}, id)
			c.SetRequest(c.Request().WithContext(ctx))

			// Warn after enriching the context so ContextHandler attaches request_id.
			if rejected {
				slog.WarnContext(ctx,
					"request_id: rejected incoming X-Request-ID, regenerating",
					"incoming_len", len(incoming))
			}

			// Set response header before next so error responses also carry the ID.
			c.Response().Header().Set(RequestIDHeader, id)

			return next(c)
		}
	}
}
