package domain

import "net/url"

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
