package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/flokiorg/lokihub/api"
)

// registerDesktopSharedRoutes mounts the full-access routes the desktop router
// forwards to the HTTP handlers instead of mirroring them one by one.
func (httpSvc *HttpService) registerDesktopSharedRoutes(g *echo.Group) {
	httpSvc.registerMCPAdmin(g)
	httpSvc.registerLspRoutes(g)
	g.GET("/cash-hubs/stats", httpSvc.allCashHubStatsHandler)
}

// isDesktopSharedPath reports whether the desktop forwards path. The OAuth
// consent routes stay out: the desktop's local listener serves /mcp only, so no
// assistant can start a sign-in there.
func isDesktopSharedPath(path string) bool {
	if strings.HasPrefix(path, "/api/mcp/oauth/") {
		return false
	}
	return path == "/api/cash-hubs/stats" ||
		strings.HasPrefix(path, "/api/mcp/") ||
		strings.HasPrefix(path, "/api/lsp/")
}

// ServeDesktop answers a desktop router call with the handler the HTTP API uses
// for that route; ok is false for a route it does not serve. It checks no
// token: the caller must have passed the desktop's own full-access gate, the
// counterpart of the JWT middleware these routes have over HTTP.
func (httpSvc *HttpService) ServeDesktop(ctx context.Context, method, route, body string) (resp json.RawMessage, ok bool, err error) {
	path, _, _ := strings.Cut(route, "?")
	if !isDesktopSharedPath(path) {
		return nil, false, nil
	}
	httpSvc.desktopOnce.Do(func() {
		httpSvc.desktopEcho = echo.New()
		httpSvc.registerDesktopSharedRoutes(httpSvc.desktopEcho.Group("/api"))
	})
	e := httpSvc.desktopEcho

	req, err := http.NewRequestWithContext(ctx, method, route, strings.NewReader(body))
	if err != nil {
		return nil, true, err
	}
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := &desktopResponse{header: http.Header{}, status: http.StatusOK}
	c := e.NewContext(req, rec)
	e.Router().Find(method, echo.GetPath(req), c)
	if err := c.Handler()(c); err != nil {
		if errors.Is(err, echo.ErrNotFound) || errors.Is(err, echo.ErrMethodNotAllowed) {
			return nil, false, nil // no such route
		}
		e.HTTPErrorHandler(err, c)
	}

	if rec.status >= http.StatusBadRequest {
		var refusal ErrorResponse
		if json.Unmarshal(rec.body.Bytes(), &refusal) != nil || refusal.Message == "" {
			refusal.Message = http.StatusText(rec.status)
		}
		return nil, true, errors.New(refusal.Message)
	}
	if out := bytes.TrimSpace(rec.body.Bytes()); len(out) > 0 {
		resp = json.RawMessage(out)
	}
	return resp, true, nil
}

// DesktopLSPServiceInfo is the attached lspd's status for the desktop's
// /api/info, or nil when no LSP service is configured.
func (httpSvc *HttpService) DesktopLSPServiceInfo(ctx context.Context) *api.LSPServiceInfo {
	if httpSvc.lspClient == nil {
		return nil
	}
	return lspStatusToInfo(httpSvc.lspClient.Status(ctx))
}

// desktopResponse keeps a handler's response in memory.
type desktopResponse struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (r *desktopResponse) Header() http.Header         { return r.header }
func (r *desktopResponse) Write(b []byte) (int, error) { return r.body.Write(b) }
func (r *desktopResponse) WriteHeader(status int)      { r.status = status }
