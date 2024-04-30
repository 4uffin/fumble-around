package page

import (
	"context"
	"net/url"
	"time"
)

// Store defines an interface for the storage and retrieval of Pages.
type Store interface {
	// Submit stores a URL so that it can be retrieved later, returning the ID
	// (which will not be zero) of the created Page record. This is a no-op if
	// the URL has already been submitted, with the existing Page record's ID
	// being returned.
	Submit(
		ctx context.Context, now time.Time, url *url.URL,
	) (
		uint64, error,
	)

	// Get returns the Page of the given ID, or ErrNotFound.
	Get(ctx context.Context, id uint64) (Page, error)

	// HighestID returns the largest Page ID in the store, or zero if there is
	// nothing stored.
	HighestID(ctx context.Context) (uint64, error)
}
