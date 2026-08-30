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
