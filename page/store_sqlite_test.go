package page

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteStore(t *testing.T) {
	type harness struct {
		ctx   context.Context
		now   time.Time
		store *SQLiteStore
	}

	newHarness := func(t *testing.T) *harness {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		t.Cleanup(cancel)

		now := time.Now().UTC()

		store, err := NewSQLiteStore(":memory:")
		require.NoError(t, err)

		return &harness{ctx, now, store}
	}

	parseURL := func(str string) *url.URL {
		u, err := url.Parse(str)
		require.NoError(t, err)
		return u
	}

	t.Run("Submit/success", func(t *testing.T) {
		var (
			h = newHarness(t)
			u = parseURL("https://google.com")
		)

		id, err := h.store.Submit(h.ctx, h.now, u)
		assert.NoError(t, err)
		assert.NotZero(t, id)

		got, err := h.store.Get(h.ctx, id)
		assert.NoError(t, err)
		assert.Equal(t, Page{id, u, h.now}, got)
	})

	t.Run("Submit/duplicate", func(t *testing.T) {
		var (
			h = newHarness(t)
			u = parseURL("https://google.com")
		)

		id, err := h.store.Submit(h.ctx, h.now, u)
		assert.NoError(t, err)
		assert.NotZero(t, id)

		id2, err := h.store.Submit(h.ctx, h.now, u)
		assert.NoError(t, err)
		assert.Equal(t, id, id2)
	})

	t.Run("Get/not_found", func(t *testing.T) {
		h := newHarness(t)
		_, err := h.store.Get(h.ctx, 666)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("HighestID/zero", func(t *testing.T) {
		h := newHarness(t)
		id, err := h.store.HighestID(h.ctx)
		assert.NoError(t, err)
		assert.Zero(t, id)
	})

	t.Run("HighestID/success", func(t *testing.T) {
		var (
			h    = newHarness(t)
			u    = parseURL("https://google.com")
			want uint64
		)

		for i := 0; i < 100; i++ {
			id, err := h.store.Submit(h.ctx, h.now, u)
			assert.NoError(t, err)

			if id > want {
				want = id
			}
		}

		got, err := h.store.HighestID(h.ctx)
		assert.NoError(t, err)
		assert.Equal(t, want, got)
	})
}
