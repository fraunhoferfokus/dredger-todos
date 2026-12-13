// Edit this file, as it is a specific handler function for your service
package rest

import (
	"dredgerTodos/core/log"
	"dredgerTodos/core/tracing"
	"dredgerTodos/usecases/messages"
	"dredgerTodos/usecases/ui"
	"dredgerTodos/web/pages"

	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Delete todo item.
func DeleteTodo(c *echo.Context) error {
	// trace span
	ctx := c.Request().Context()
	ctx, span := tracing.Tracer.Start(ctx, "logMessage")
	defer span.End()

	session, err := getSession(c)
	if err != nil {
		log.Error().Err(err).Msg("DeleteTodo failed")
		return c.NoContent(http.StatusInternalServerError)
	}

	log.Info().Str("session", session.Values["id"].(string)).Str("traceId", span.SpanContext().TraceID().String()).Str("spanId", span.SpanContext().SpanID().String()).Str("path", "/").Msg("DeleteTodo")

	id, _ := strconv.Atoi(c.Param("id"))
	ses := session.Values["id"].(string)

	ui.DeleteTodo(ses, id)
	lzr := i18n.NewLocalizer(pages.Bundle, pages.Language(c))
	todos := messages.Todos(ses)
	return Render(c, http.StatusOK, pages.Todos(lzr, todos))
}
