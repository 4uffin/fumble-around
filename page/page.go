// Package page deals with types and storage of pages which have been submitted
// for discovery.
package page

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"git.sr.ht/~adnano/go-gemini"
)

// GeminiClient is an interface wrapper of the gemini.Client type.
type GeminiClient interface {
	Do(context.Context, *gemini.Request) (*gemini.Response, error)
}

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
	if !strings.HasPrefix(strings.ToLower(str), "gemini://") {
		str = "gemini://" + str
	}

	u, err := url.Parse(str)
	if err != nil {
		return nil, errors.New("Submission is not a URL")
	}

	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "gemini" {
		return nil, errors.New("The URL must start with 'gemini://'")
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
		return nil, errors.New("The URL is too long")
	}

	return u, nil
}

func validateResponse(res *gemini.Response) error {
	if res.Status.Class() != gemini.StatusSuccess {
		return fmt.Errorf(
			"The server responded with status code %d (%v)",
			res.Status,
			res.Status,
		)
	}

	meta, _, _ := strings.Cut(res.Meta, ";")

	if meta != "text/gemini" {
		return errors.New(
			"The URL resolves to a file which is not a gemtext file",
		)
	}

	return nil
}

// Get fetches and returns the page for a given URL, or returns an error if the
// returned page is not suitable for being included as a discoverable page. The
// returned Response must have its Body closed.
//
// The returned error can be displayed to a user.
func Get(
	ctx context.Context, client GeminiClient, u *url.URL,
) (
	*gemini.Response, error,
) {
	req, err := gemini.NewRequest(u.String())
	if err != nil {
		panic(fmt.Sprintf("Couldn't create request for %v: %v", u, err))
	}

	res, err := client.Do(ctx, req)
	if err != nil {
		return nil, errors.New("The capsule at the URL is not available")
	}

	if err := validateResponse(res); err != nil {
		res.Body.Close()
		return nil, err
	}

	return res, nil
}
