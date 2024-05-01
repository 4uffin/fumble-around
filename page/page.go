// Package page deals with types and storage of pages which have been submitted
// for discovery.
package page

import (
	"errors"
	"net/url"
	"strings"
	"time"
)

// Page describes the fields of a discoverable page.
type Page struct {
	ID          uint64
	URL         *url.URL
	SubmittedAt time.Time
}

// ParseURL parses a string as a URL which will be submitted to the Store, also
// validating that URL.
//
// The returned error can be displayed to a user.
func ParseURL(str string) (*url.URL, error) {
	u, err := url.Parse(str)
	if err != nil {
		return nil, errors.New("Submission is not a URL")
	}

	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "gemini" {
		return nil, errors.New("The URL must start with gemini://")
	}

	u.Host = strings.ToLower(u.Host)
	if u.Hostname() == "" {
		return nil, errors.New("A domain name is required")
	}

	if u.Path == "" {
		u.Path = "/"
	}

	if u.User != nil {
		return nil, errors.New("User/password is not allowed in the URL")
	}

	if u.Fragment != "" {
		return nil, errors.New("A fragment (part after #) is not allowed in the URL")
	}

	if len(u.String()) > 1024 {
		return nil, errors.New("Too long")
	}

	return u, nil
}
