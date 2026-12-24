package http

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An assistant key's lifetime is bounded like the OAuth consent's. A negative
// one used to be read as "never expires", and a huge one overflowed the date.
func TestMCPConnections_BoundExpiry(t *testing.T) {
	_, httpSvc, _ := newRoutesTestServer(t)
	for _, days := range []string{"-1", "366", "99999999999"} {
		_, ok, err := httpSvc.ServeDesktop(context.Background(), http.MethodPost, "/api/mcp/connections",
			`{"name":"Helper","groups":{"node":"read"},"expiresInDays":`+days+`}`)
		require.True(t, ok)
		assert.EqualError(t, err, "expiry must be 0 (never) to 365 days", days)
	}
}
