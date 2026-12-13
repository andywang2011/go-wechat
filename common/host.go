package common

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// ResolveHost validates a configured API host and returns it without a trailing
// slash. An empty host resolves to DefaultAPIHost.
//
// The host receives app secrets and access tokens in every request, so only
// https is accepted. Plain http is allowed for loopback addresses only, which
// keeps httptest servers usable. Userinfo, query and fragment are rejected.
func ResolveHost(host string) (string, error) {
	if host == "" {
		return DefaultAPIHost, nil
	}
	u, err := url.Parse(host)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("wechat: invalid host %q", host)
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("wechat: host must not contain userinfo, query or fragment")
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !isLoopback(u.Hostname()) {
			return "", fmt.Errorf("wechat: host %q must use https", u.Hostname())
		}
	default:
		return "", fmt.Errorf("wechat: unsupported host scheme %q", u.Scheme)
	}
	return strings.TrimRight(host, "/"), nil
}

func isLoopback(h string) bool {
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}
