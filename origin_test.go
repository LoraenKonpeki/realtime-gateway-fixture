package gateway

import (
	"net/http/httptest"
	"testing"
)

func TestSameOrigin(t *testing.T) {
	r := httptest.NewRequest("GET", "http://chat.test/socket", nil)
	r.Host = "chat.test"
	r.Header.Set("Origin", "chat.test")
	if !UpgradeAllowed(r, true) { t.Fatal("same origin should be accepted") }
}

func TestUnauthenticatedRejected(t *testing.T) {
	r := httptest.NewRequest("GET", "http://chat.test/socket", nil)
	r.Host = "chat.test"
	r.Header.Set("Origin", "chat.test")
	if UpgradeAllowed(r, false) { t.Fatal("anonymous socket should be rejected") }
}

func TestTrustedProxyOrigin(t *testing.T) {
	r := httptest.NewRequest("GET", "http://internal/socket", nil)
	r.Host = "internal"
	r.Header.Set("Origin", "chat.test")
	r.Header.Set("X-Forwarded-Host", "chat.test")
	if !UpgradeAllowed(r, true) { t.Fatal("proxy origin should be accepted") }
}
