package domain

import (
	"net/url"
	"strings"
)

// checkURL returns what is wrong with a URL, or "" if it is valid.
func checkURL(s string) string {
	if s == "" {
		return "required"
	}

	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "must be an http or https URL"
	}

	return ""
}

// isLinkedIn checks if a URL host is linkedin.com or one of its subdomains.
func isLinkedIn(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}

	host := strings.ToLower(u.Hostname())
	return host == "linkedin.com" || strings.HasSuffix(host, ".linkedin.com")
}
