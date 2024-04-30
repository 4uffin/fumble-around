// Package page deals with types and storage of pages which have been submitted
// for discovery.
package page

import (
	"net/url"
	"time"
)

// Page describes the fields of a discoverable page.
type Page struct {
	ID          uint64
	URL         *url.URL
	SubmittedAt time.Time
}
