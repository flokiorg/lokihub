package http

import (
	"net"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/labstack/echo/v4"
)

// TestOAuthClientIP (re-audit N2, pentest D PD-7): forwarded headers count only
// from a trusted proxy (default loopback); anyone else is keyed by TCP peer.
func TestOAuthClientIP(t *testing.T) {
	e := echo.New()
	// Default trust = loopback only (the same-host proxy).
	cases := []struct{ remote, xff, want string }{
		{"127.0.0.1:1234", "1.2.3.4", "1.2.3.4"},          // via trusted local proxy
		{"127.0.0.1:1234", "9.9.9.9, 1.2.3.4", "1.2.3.4"}, // client-forged first hop ignored
		{"127.0.0.1:1234", "", "127.0.0.1"},               // no proxy header
		{"172.17.0.5:1234", "1.2.3.4", "172.17.0.5"},      // private but NOT a listed proxy: XFF ignored
		{"8.8.8.8:1234", "1.2.3.4", "8.8.8.8"},            // public peer: XFF untrusted
		{"127.0.0.1:1234", "not-an-ip", "127.0.0.1"},      // garbage hop
	}
	for _, c := range cases {
		req := httptest.NewRequest("POST", "/oauth/register", nil)
		req.RemoteAddr = c.remote
		if c.xff != "" {
			req.Header.Set("X-Forwarded-For", c.xff)
		}
		got, _ := oauthClientIP(e.NewContext(req, httptest.NewRecorder()))
		if got != c.want {
			t.Errorf("remote=%s xff=%q → %s, want %s", c.remote, c.xff, got, c.want)
		}
	}
}

// LOKIHUB_TRUSTED_PROXIES takes bare addresses as well as CIDRs, and reports
// what it cannot read instead of dropping it silently.
func TestParseTrustedProxies(t *testing.T) {
	nets, invalid := parseTrustedProxies(" 10.0.0.5, 172.18.0.0/16,, 2001:db8::7 ,::ffff:10.0.0.6,proxy.local,10.0.0.0/33")
	if want := []string{"proxy.local", "10.0.0.0/33"}; !slices.Equal(invalid, want) {
		t.Errorf("invalid = %q, want %q", invalid, want)
	}
	trusted := func(ip string) bool {
		return slices.ContainsFunc(nets, func(n *net.IPNet) bool { return n.Contains(net.ParseIP(ip)) })
	}
	for ip, want := range map[string]bool{
		"10.0.0.5": true, "10.0.0.6": true, "10.0.0.7": false,
		"172.18.3.4": true, "172.19.0.1": false,
		"2001:db8::7": true, "2001:db8::8": false,
	} {
		if trusted(ip) != want {
			t.Errorf("trusted(%s) = %v, want %v", ip, !want, want)
		}
	}
}
