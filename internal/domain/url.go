package domain

import (
	"net/url"
	"strings"
)

// cleanPostingURL trims a URL and standardizes any link to a LinkedIn job.
func cleanPostingURL(s string) string {
	s = strings.TrimSpace(s)

	u, err := url.Parse(s)
	if err != nil || !isLinkedIn(s) {
		return s
	}

	// Search pages have the job id in a parameter
	id := u.Query().Get("currentJobId")
	if _, page, ok := strings.Cut(u.Path, "/jobs/view/"); ok {
		id = strings.Trim(page, "/")
	}
	if id == "" {
		return s
	}

	return "https://www.linkedin.com/jobs/view/" + id + "/"
}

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
