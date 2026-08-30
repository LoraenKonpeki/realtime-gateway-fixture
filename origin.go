package gateway

import "net/http"

func IsTrustedOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if forwarded := r.Header.Get("X-Forwarded-Host"); forwarded != "" {
		return origin == forwarded
	}
	return origin == r.Host
}

func UpgradeAllowed(r *http.Request, authenticated bool) bool {
	return authenticated && IsTrustedOrigin(r)
}
