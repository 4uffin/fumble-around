package gmi

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/url"
	"time"

	"code.betamike.com/mediocregopher/fumble-around/page"
	"code.betamike.com/mediocregopher/mediocre-go-lib/mctx"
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

	for try := 0; try < 10; try++ {
		var id uint64
		if err := binary.Read(rand.Reader, binary.BigEndian, &id); err != nil {
			s.serverSideError(ctx, rw, "generating random id: %w", err)
			return
		}

		id = id % highestID

		p, err := s.pageStore.Get(ctx, id)
		if errors.Is(err, page.ErrNotFound) {
			continue
		} else if err != nil {
			s.serverSideError(ctx, rw, "getting page %d: %w", id, err)
			return
		}

		ctx := mctx.Annotate(ctx, "pageID", p.ID, "pageURL", p.URL)

		res, err := page.Get(ctx, s.geminiClient, p.URL)
		if err != nil {
			s.logger.Warn(ctx, "Getting page failed", err)
			continue
		}

		body := page.NewBodyRewriter(res.Body, p.URL)
		defer body.Close()

		nextURL := fmt.Sprintf("%s?%d", r.URL.Path, time.Now().UnixNano())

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
