package client

import (
	"net"
	"net/url"
	"strings"
)

func safeAPIURL(u *url.URL) bool {
	host := u.Hostname()
	if host == "" || u.User != nil {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	return u.Scheme == "http" && (strings.ToLower(host) == "localhost" || net.ParseIP(host).IsLoopback())
}

func sameOrigin(base, target *url.URL) bool {
	return target.User == nil && target.Scheme == base.Scheme && strings.ToLower(target.Hostname()) == strings.ToLower(base.Hostname()) && effectivePort(target) == effectivePort(base)
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

func (c *Client) IsAPIOrigin(raw string) bool {
	base, err := url.Parse(c.BaseURL)
	if err != nil || !safeAPIURL(base) {
		return false
	}
	target, err := url.Parse(raw)
	return err == nil && sameOrigin(base, target)
}
