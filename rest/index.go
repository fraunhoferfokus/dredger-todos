// Edit this file, as it is a specific handler function for your service
package rest

import (
	"dredgerTodos/core/log"
	"dredgerTodos/core/tracing"
	"dredgerTodos/web/pages"

	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Returns the index page
func Index(c *echo.Context) error {
	// trace span
	ctx := c.Request().Context()
	ctx, span := tracing.Tracer.Start(ctx, "logMessage")
	defer span.End()

	log.Info().Str("traceId", span.SpanContext().TraceID().String()).Str("spanId", span.SpanContext().SpanID().String()).Str("path", "/").Msg("Index")

	lzr := i18n.NewLocalizer(pages.Bundle, pages.Language(c))
	return Render(c, http.StatusOK, pages.Index(lzr))
}
