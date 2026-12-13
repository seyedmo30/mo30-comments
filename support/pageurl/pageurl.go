package pageurl

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"app/services"
)

func Canonical(ctx context.Context, raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("page URL must be an absolute HTTP or HTTPS URL")
	}
	host := strings.ToLower(u.Hostname())
	allowed := false
	for _, configured := range services.From(ctx).CommentHosts {
		if strings.TrimSpace(configured) == host {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", errors.New("page URL host is not allowed")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
		u.Host = host
	}
	if u.Path == "" {
		u.Path = "/"
	}
	u.Fragment = ""
	u.RawFragment = ""
	query := u.Query()
	for key := range query {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "utm_") || lower == "fbclid" || lower == "gclid" {
			query.Del(key)
		}
	}
	u.RawQuery = query.Encode()
	return u.String(), nil
}
