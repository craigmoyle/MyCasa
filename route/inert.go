package route

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// inertPolicy lets the browser show a file but not run anything in it: the reply comes from the dashboard's own
// origin, so a script in a downloaded HTML or SVG file would otherwise act as the dashboard.
const inertPolicy = "script-src 'none'; form-action 'none'; base-uri 'none'"

// inert marks a reply that carries one of the user's files.
func inert(h http.Header) {
	h.Set("Content-Security-Policy", inertPolicy)
	h.Set("X-Content-Type-Options", "nosniff")
}

func inertReply(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		inert(ctx.Response().Header())
		return next(ctx)
	}
}
