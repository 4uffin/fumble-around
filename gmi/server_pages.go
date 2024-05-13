package gmi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/url"
	"strconv"
	"strings"
	"time"

	"dev.mediocregopher.com/fumble-around.git/page"
	"dev.mediocregopher.com/mediocre-go-lib.git/mctx"
	"git.sr.ht/~adnano/go-gemini"
)

func (s *Server) pagesSubmitHandler(
	ctx context.Context, rw gemini.ResponseWriter, r *gemini.Request,
) {
	if r.URL.RawQuery == "" {
		rw.WriteHeader(
			gemini.StatusInput,
			"Please provide a gemini URL for others to discover",
		)
		return
	}

	urlStr, err := url.QueryUnescape(r.URL.RawQuery)
	if err != nil {
		s.logger.Warn(ctx, "Invalid raw query", err)
		rw.WriteHeader(gemini.StatusBadRequest, "Invalid query")
		return
	}

	u, err := page.ParseURL(urlStr)
	if err != nil {
		body := `The submitted URL isn't valid. %w.

=> %s Try a different URL`
		s.renderError(ctx, rw, body, err, r.URL.Path)
		return
	}

	res, err := page.Get(ctx, s.geminiClient, u)
	if err != nil {
		body := `The submitted URL does not lead to a suitable capsule page. %w.

=> %s Try a different URL`
		s.renderError(ctx, rw, body, err, r.URL.Path)
		return
	}
	defer res.Body.Close()

	if _, err := s.pageStore.Submit(ctx, time.Now(), u); err != nil {
		s.serverSideError(ctx, rw, "Submitting url %#v: %w", u, err)
	}

	s.renderTpl(ctx, "pages/submit_success.gmi", rw, struct {
		URL string
	}{
		u.String(),
	})
}

func (s *Server) pagesNextHandler(
	ctx context.Context, rw gemini.ResponseWriter, r *gemini.Request,
) {
	highestID, err := s.pageStore.HighestID(ctx)
	if err != nil {
		s.serverSideError(ctx, rw, "calling HighestID: %w", err)
		return
	} else if highestID == 0 {
		s.renderError(ctx, rw, "Sorry, there's no pages to discover!")
		return
	}

	highestIDF64 := float64(highestID)

	if q := r.URL.RawQuery; q != "" {
		if lastIDStr, _, ok := strings.Cut(q, "-"); ok {
			lastID, err := strconv.ParseUint(lastIDStr, 10, 64)
			if err != nil {
				s.renderError(ctx, rw, "Invalid query in URL")
				return
			}

			lastIDF64 := float64(lastID)

			// In general we want to ensure that the next chosen ID is less than
			// (older than) the last, so there's less chance of a user getting
			// repeated content. However once we get too low this becomes
			// counterproductive, so once the user 20% through the catalog we
			// open it back up to them (by not overwriting highest ID).
			if lastIDF64/highestIDF64 > 0.2 {
				highestID = lastID
				highestIDF64 = float64(highestID)
			}
		}
	}

	for try := 0; try < 10; try++ {
		if ctx.Err() != nil {
			break
		}

		var (
			x  = rand.Float64()
			y  = 1 - math.Pow(x, 1.75)
			id = uint64(highestIDF64 * y)
		)

		ctx := mctx.Annotate(ctx, "pageID", id)

		p, err := s.pageStore.Get(ctx, id)
		if errors.Is(err, page.ErrNotFound) {
			s.logger.WarnString(ctx, "Page not found")
			continue
		} else if err != nil {
			s.serverSideError(ctx, rw, "getting page %d: %w", id, err)
			return
		}

		ctx = mctx.Annotate(ctx, "pageURL", p.URL)

		var res *gemini.Response
		{
			s.logger.Info(ctx, "Getting page")
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			if res, err = page.Get(ctx, s.geminiClient, p.URL); err != nil {
				cancel()
			} else {
				defer cancel()
			}
		}

		if err != nil {
			s.logger.Warn(ctx, "Getting page failed", err)
			continue
		}

		s.logger.Info(ctx, "Serving page")
		body := page.NewBodyRewriter(res.Body, p.URL)
		defer body.Close()

		nextURL := fmt.Sprintf(
			"%s?%d-%d", r.URL.Path, p.ID, time.Now().UnixNano(),
		)

		s.renderTpl(ctx, "pages/next_header.gmi", rw, struct {
			URL     string
			NextURL string
		}{
			URL:     p.URL.String(),
			NextURL: nextURL,
		})

		io.Copy(rw, body)
		return
	}

	s.renderError(ctx, rw, "Server has given up trying to find a page it can serve, sorry!")
}
