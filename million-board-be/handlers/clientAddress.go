package handlers

import (
	"net"
	"net/http"
	"strings"
)

// clientAddress returns the address of the player, or "" if it's hidden by a local proxy.
// The headers are only trusted if the request comes from a proxy on a private network.
// The proxy has to set them, with nginx:
//
//	proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
func clientAddress(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	ip := net.ParseIP(host)
	if ip == nil || !(ip.IsLoopback() || ip.IsPrivate()) {
		return host
	}

	// the last address is the one added by our proxy, the client can fake the others
	forwarded := r.Header.Values("X-Forwarded-For")
	if len(forwarded) > 0 {
		addresses := strings.Split(forwarded[len(forwarded)-1], ",")
		if last := net.ParseIP(strings.TrimSpace(addresses[len(addresses)-1])); last != nil {
			return last.String()
		}
	}
	if ip.IsLoopback() {
		return ""
	}
	return host
}
