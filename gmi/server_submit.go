package gmi

import (
	"context"
	"net/url"
	"time"

	"code.betamike.com/mediocregopher/fumble-around/page"
	"git.sr.ht/~adnano/go-gemini"
)

func (s *Server) SubmitHandler(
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
		body := `The URL you submitted isn't valid. %w

=> /submit.gmi Retry`
		s.renderError(ctx, rw, body, err)
		return
	}

	if _, err := s.pageStore.Submit(ctx, time.Now(), u); err != nil {
		s.serverSideError(ctx, rw, "Submitting url %#v: %w", u, err)
	}

	s.renderTpl(ctx, "submit_success.gmi", rw, struct {
		URL string
	}{
		u.String(),
	})
}
