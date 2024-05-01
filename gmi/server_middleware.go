package gmi

import (
	"context"

	"code.betamike.com/mediocregopher/mediocre-go-lib/mctx"
	"git.sr.ht/~adnano/go-gemini"
)

func (s *Server) logReqMiddleware(h gemini.Handler) gemini.Handler {

	type logCtxKey string

	return gemini.HandlerFunc(func(
		ctx context.Context,
		rw gemini.ResponseWriter,
		r *gemini.Request,
	) {
		ctx = mctx.Annotate(ctx, logCtxKey("reqURL"), r.URL.String())
		h.ServeGemini(ctx, rw, r)
		s.logger.Info(ctx, "Handled gemini request")
	})
}
