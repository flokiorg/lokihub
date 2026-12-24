package http

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/flokiorg/lokihub/config"
	"github.com/flokiorg/lokihub/events"
	"github.com/flokiorg/lokihub/logger"
	"github.com/flokiorg/lokihub/tests/db"
	"github.com/flokiorg/lokihub/tests/mocks"
)

// newRoutesTestServer serves the shared routes over mocks; checks counts the
// unlock-password checks its handlers make, every one of which fails.
func newRoutesTestServer(t *testing.T) (e *echo.Echo, httpSvc *HttpService, checks *int) {
	t.Helper()
	logger.Init(strconv.Itoa(int(zerolog.ErrorLevel)))
	gormDb, err := db.NewDB(t)
	require.NoError(t, err)
	t.Cleanup(func() { db.CloseDB(gormDb) })

	checks = new(int)
	cfg := mocks.NewMockConfig(t)
	cfg.On("GetEnv").Return(&config.AppConfig{})
	cfg.On("GetJWTSecret").Return("secret", nil).Maybe()
	cfg.On("CheckUnlockPassword", mock.Anything).Return(func(string) bool { *checks++; return false }).Maybe()
	svc := mocks.NewMockService(t)
	svc.On("GetDB").Return(gormDb)
	svc.On("GetConfig").Return(cfg)
	svc.On("GetKeys").Return(mocks.NewMockKeys(t))
	svc.On("GetHubInfoSvc").Return(mocks.NewMockHubInfoService(t))
	svc.On("GetAppStoreSvc").Return(&mocks.MockAppStoreService{}).Maybe()
	stubInfoCaches(svc)

	e = echo.New()
	httpSvc = NewHttpService(svc, events.NewEventPublisher())
	httpSvc.RegisterSharedRoutes(e)
	return e, httpSvc, checks
}

// The password routes take JSON only: echo also binds XML, which used to skip
// the limiter and so allowed unlimited password guesses. The refusal comes
// before the limiter, so a cross-site no-cors POST cannot use the owner's
// budget either (pentest R3-B).
func TestPasswordRoutes_RefuseNonJSONBeforeTheLimiter(t *testing.T) {
	e, _, checks := newRoutesTestServer(t)
	post := func(path, contentType, body string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
		req.RemoteAddr = "203.0.113.9:1234"
		if contentType != "" {
			req.Header.Set(echo.HeaderContentType, contentType)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec.Code
	}

	for _, path := range []string{"/api/start", "/api/unlock", "/api/backup"} {
		*checks = 0
		for _, contentType := range []string{"application/xml", "text/xml; charset=utf-8", echo.MIMEApplicationForm, "text/plain", "application/jsonx", ""} {
			assert.Equal(t, http.StatusUnsupportedMediaType,
				post(path, contentType, `<r><UnlockPassword>guess</UnlockPassword><Permission>full</Permission></r>`),
				"%s %q", path, contentType)
		}
		assert.Zero(t, *checks, "%s: no password was checked", path)

		guess := `{"unlockPassword":"guess","permission":"full"}`
		first := post(path, "application/json; charset=utf-8", guess)
		assert.NotContains(t, []int{http.StatusUnsupportedMediaType, http.StatusTooManyRequests}, first,
			"%s: the refused requests left the budget alone", path)
		assert.Equal(t, 1, *checks, path)
		limited := false
		for range 5 { // more than one, should this machine stall for a second
			limited = limited || post(path, echo.MIMEApplicationJSON, guess) == http.StatusTooManyRequests
		}
		assert.True(t, limited, "%s: JSON guesses are limited", path)
	}
}
