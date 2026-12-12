package controllers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

// uploadDeadline overrides the server's global Read/Write timeouts (15s/30s, set in
// cmd/api/main.go) for handlers that accept large file uploads. A ~150 MB video can
// take minutes to receive on a slow mobile connection and then stream to object
// storage, which would otherwise exceed the global deadlines and abort the request
// mid-body. The upstream proxy (nginx) then surfaces that aborted connection as a
// 502 Bad Gateway. ~5 Mbps still finishes 150 MB inside this window.
const uploadDeadline = 5 * time.Minute

// extendUploadDeadline pushes the current connection's read and write deadlines out
// to uploadDeadline. Call it at the very start of any handler that reads a large
// multipart body, before touching the request body. Scoped per-handler so every
// other route keeps the strict global timeouts.
func extendUploadDeadline(c echo.Context) {
	rc := http.NewResponseController(c.Response())
	deadline := time.Now().Add(uploadDeadline)
	_ = rc.SetReadDeadline(deadline)
	_ = rc.SetWriteDeadline(deadline)
}
