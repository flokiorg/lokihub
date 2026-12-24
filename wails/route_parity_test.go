package wails

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/flokiorg/lokihub/api"
	"github.com/flokiorg/lokihub/apps"
	"github.com/flokiorg/lokihub/config"
	"github.com/flokiorg/lokihub/events"
	"github.com/flokiorg/lokihub/http"
	"github.com/flokiorg/lokihub/logger"
	tdb "github.com/flokiorg/lokihub/tests/db"
	"github.com/flokiorg/lokihub/tests/mocks"
	"github.com/flokiorg/lokihub/ttlcache"
)

// httpOnlyRoutes are the HTTP API routes the desktop router leaves out on
// purpose, each with its reason. Anything else the server serves, the desktop
// must serve too: its screens are the same.
var httpOnlyRoutes = map[string]string{
	"GET /api/mcp/oauth/consent/:id":          "OAuth sign-in needs /oauth/authorize, which the desktop's local listener does not serve",
	"POST /api/mcp/oauth/consent/:id/approve": "as above",
	"POST /api/mcp/oauth/consent/:id/deny":    "as above",
	"GET /api/lsps5/events":                   "a server-sent event stream; the desktop gets these events from the Wails runtime",
	"POST /api/lsps5/webhook-callback":        "called by LSPs over the network, never by the screens",
}

// nativeDialogRoutes open a file dialog on the desktop, which ends a test
// process that has no window.
var nativeDialogRoutes = map[string]bool{"/api/backup": true, "/api/restore": true}

// parityStubAPI answers the one call the router makes from a goroutine, where a
// panic cannot be recovered.
type parityStubAPI struct{ authzStubAPI }

func (*parityStubAPI) Start(*api.StartRequest) error { return nil }

func (*parityStubAPI) GetInfo(context.Context) (*api.InfoResponse, error) {
	return &api.InfoResponse{Running: true}, nil
}

// newParityApp is a desktop app over the real HTTP service. Its mocks panic,
// rather than fail the test, on a call they do not expect.
func newParityApp(t *testing.T, env config.AppConfig) (*WailsApp, *echo.Echo) {
	t.Helper()
	logger.Init("4")
	gormDB, err := tdb.NewDB(t)
	require.NoError(t, err)
	t.Cleanup(func() { tdb.CloseDB(gormDB) })
	cfg, svc, keys := &mocks.MockConfig{}, &mocks.MockService{}, &mocks.MockKeys{}
	cfg.On("GetEnv").Return(&env)
	cfg.On("GetDefaultWorkDir").Return("/data")
	cfg.On("Get", mock.Anything, mock.Anything).Return("", nil)
	svc.On("GetDB").Return(gormDB)
	svc.On("GetConfig").Return(cfg)
	svc.On("GetKeys").Return(keys)
	svc.On("GetHubInfoSvc").Return(&mocks.MockHubInfoService{})
	svc.On("GetAppStoreSvc").Return(&mocks.MockAppStoreService{})
	svc.On("GetOrderInfoCache").Return((*ttlcache.Cache[string])(nil))
	svc.On("GetListedInfoCache").Return((*ttlcache.Cache[uint])(nil))

	publisher := events.NewEventPublisher()
	httpSvc := http.NewHttpService(svc, publisher)
	e := echo.New()
	httpSvc.RegisterSharedRoutes(e)
	return &WailsApp{
		api: &parityStubAPI{}, ctx: context.Background(), svc: svc, httpSvc: httpSvc,
		appsSvc: apps.NewAppsService(gormDB, publisher, keys, cfg),
	}, e
}

// Every route the HTTP server offers the frontend works on the desktop too,
// unless httpOnlyRoutes says why not.
func TestDesktopServesEveryHTTPRoute(t *testing.T) {
	app, e := newParityApp(t, config.AppConfig{})
	// handled reports whether the router knows the route. A handler that gets
	// as far as panicking on a missing backend counts: it was routed.
	handled := func(route, method string) (ok bool) {
		app.session.markUnlocked("full") // stop and logout drop it
		defer func() {
			if recover() != nil {
				ok = true
			}
		}()
		resp := app.WailsRequestRouter(route, method, "{}")
		require.NotEqual(t, errFullAccessRequired, resp.Error, "%s %s", method, route)
		return !strings.HasPrefix(resp.Error, "Unhandled route")
	}
	param := regexp.MustCompile(`:[A-Za-z]+`)
	samples := map[string]string{
		"/api/lsps/:pubkey/trust": "/api/lsps/02" + strings.Repeat("ab", 32) + "/trust",
		"/api/lsps/:pubkey/check": "/api/lsps/02" + strings.Repeat("ab", 32) + "/check",
		"/api/mempool":            "/api/mempool?endpoint=/v1/fees/recommended",
		"/api/node/network-graph": "/api/node/network-graph?nodeIds=02ab",
		"/api/log/:type":          "/api/log/app",
	}

	seen := map[string]bool{}
	for _, r := range e.Routes() {
		if !strings.HasPrefix(r.Path, "/api/") || strings.Contains(r.Path, "*") ||
			strings.HasPrefix(r.Path, "/api/test/") || nativeDialogRoutes[r.Path] {
			continue
		}
		name := r.Method + " " + r.Path
		seen[name] = true
		route := samples[r.Path]
		if route == "" {
			route = param.ReplaceAllString(r.Path, "1")
		}
		if _, httpOnly := httpOnlyRoutes[name]; httpOnly {
			assert.False(t, handled(route, r.Method), "%s works on the desktop: drop it from httpOnlyRoutes", name)
			continue
		}
		assert.True(t, handled(route, r.Method), "%s does not work on the desktop", name)
	}
	assert.Greater(t, len(seen), 100, "the HTTP routes were enumerated")
	for name := range httpOnlyRoutes {
		assert.True(t, seen[name], "%s is no longer an HTTP route", name)
	}
}

// The routes forwarded to the HTTP handlers answer as they do over HTTP, and
// the handlers' refusals reach the screens as errors.
func TestDesktopForwardsToTheHTTPHandlers(t *testing.T) {
	app, _ := newParityApp(t, config.AppConfig{})
	app.session.markUnlocked("full")
	app.httpSvc.SetMCPLoopbackController(&mcpLoopback{app: app})

	controls := app.WailsRequestRouter("/api/mcp/controls", "GET", "")
	require.Empty(t, controls.Error)
	raw, err := json.Marshal(controls.Body) // as the Wails bridge does
	require.NoError(t, err)
	assert.JSONEq(t, `{"paused":false,"loopbackSupported":true,"loopbackPort":0,"approvalLimitLoki":10000,"spentLoki24h":0}`, string(raw))

	assert.Equal(t, "port must be between 1024 and 65535 (or 0 to turn local access off)",
		app.WailsRequestRouter("/api/mcp/controls", "PUT", `{"loopbackPort":80}`).Error)
	assert.Equal(t, "no such action", app.WailsRequestRouter("/api/mcp/pending/x/deny", "POST", "").Error)
	assert.Equal(t, "LSP service is not configured", app.WailsRequestRouter("/api/lsp/summary", "GET", "").Error)
	activity := app.WailsRequestRouter("/api/mcp/activity?limit=50", "GET", "")
	assert.Empty(t, activity.Error)
	assert.Contains(t, app.WailsRequestRouter("/api/mcp/nope", "GET", "").Error, "Unhandled route")
}

// Forwarded routes have no token check of their own, so the desktop gate must
// refuse them to a readonly or locked session, as the JWT middleware does over
// HTTP.
func TestDesktopForwardedRoutesNeedFullAccess(t *testing.T) {
	app, e := newParityApp(t, config.AppConfig{})
	for _, r := range e.Routes() {
		if !strings.HasPrefix(r.Path, "/api/mcp/") && !strings.HasPrefix(r.Path, "/api/lsp/") &&
			r.Path != "/api/cash-hubs/stats" && !strings.HasPrefix(r.Path, "/api/listings") {
			continue
		}
		route := strings.ReplaceAll(r.Path, ":id", "1")
		app.session.markUnlocked("readonly")
		assert.Equal(t, errFullAccessRequired, app.WailsRequestRouter(route, r.Method, "{}").Error, "readonly: %s %s", r.Method, route)
		app.session.markLocked()
		assert.Equal(t, errFullAccessRequired, app.WailsRequestRouter(route, r.Method, "{}").Error, "locked: %s %s", r.Method, route)
	}
}

// The sidebar shows the LSP console only when /api/info says an lspd is
// attached, so the desktop's info must carry that status as the server's does.
func TestDesktopInfoCarriesTheLSPService(t *testing.T) {
	app, _ := newParityApp(t, config.AppConfig{LSPServiceEndpoint: "http://127.0.0.1:1", LSPServiceNsec: strings.Repeat("01", 32)})
	info, ok := app.WailsRequestRouter("/api/info", "GET", "").Body.(api.InfoResponse)
	require.True(t, ok)
	require.NotNil(t, info.LSPService)
	assert.True(t, info.LSPService.Configured)

	app, _ = newParityApp(t, config.AppConfig{})
	info = app.WailsRequestRouter("/api/info", "GET", "").Body.(api.InfoResponse)
	assert.Nil(t, info.LSPService)
}
