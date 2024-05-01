package page

import (
	"context"
	"net/url"
	"time"
)

// Statistics are returned from the GetStatistics method.
type Statistics struct {
	NumPages           uint64
	LastSubmission     time.Time
	SubmissionsLast24H uint64
}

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

	// GetStatistics returns datapoints about the current pages dataset.
	// Statistics will be the empty value if there is no data.
	GetStatistics(ctx context.Context, now time.Time) (Statistics, error)
}
