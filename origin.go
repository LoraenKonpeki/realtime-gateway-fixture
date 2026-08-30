package gateway

import "net/http"

func IsTrustedOrigin(r *http.Request) bool {
	return r.Header.Get("Origin") == r.Host
}

func UpgradeAllowed(r *http.Request, authenticated bool) bool {
	return authenticated && IsTrustedOrigin(r)
}
