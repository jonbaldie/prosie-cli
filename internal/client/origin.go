package client

import (
	"fmt"
	"net"
	"net/http"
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
	return target.User == nil && target.Scheme == base.Scheme &&
		strings.ToLower(target.Hostname()) == strings.ToLower(base.Hostname()) &&
		effectivePort(target) == effectivePort(base)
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

type redirectPolicy func(*http.Request, []*http.Request) error

func restrictRedirects(next redirectPolicy) redirectPolicy {
	return func(req *http.Request, via []*http.Request) error {
		if !sameOrigin(via[0].URL, req.URL) {
			return fmt.Errorf("refusing redirect outside the API origin")
		}
		if len(via) >= 10 {
			return fmt.Errorf("stopped after 10 redirects")
		}
		if next != nil {
			return next(req, via)
		}
		return nil
	}
}
