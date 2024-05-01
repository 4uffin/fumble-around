package gmi

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"path"
	"strings"
	"text/template"

	"code.betamike.com/mediocregopher/mediocre-go-lib/mctx"
	"git.sr.ht/~adnano/go-gemini"
)

//go:embed tpl
var tplFS embed.FS

type tplRenderer struct {
	Payload any
}

func (s *Server) loadTpls() error {
	s.tpls = template.New("")

	return fs.WalkDir(tplFS, "tpl", func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		body, err := fs.ReadFile(tplFS, path)
		if err != nil {
			panic(err)
		}

		path = strings.TrimPrefix(path, "tpl/")

		s.tpls, err = s.tpls.New(path).Parse(string(body))
		if err != nil {
			return fmt.Errorf("parsing %q as template: %w", path, err)
		}

		return nil
	})
}

func (s *Server) renderTpl(
	ctx context.Context, tplPath string, rw gemini.ResponseWriter, payload any,
) {
	mimeType := mime.TypeByExtension(path.Ext(tplPath))

	ctx = mctx.Annotate(ctx,
		"tplPath", tplPath,
		"mimeType", mimeType,
	)

	tpl := s.tpls.Lookup(tplPath)

	if tpl == nil {
		s.serverSideError(ctx, rw, "tplPath not found")
		return
	}

	if mimeType != "" {
		rw.SetMediaType(mimeType)
	}

	buf := new(bytes.Buffer)

	err := tpl.Execute(buf, tplRenderer{
		Payload: payload,
	})

	if err != nil {
		s.serverSideError(ctx, rw, "rendering template: %w", err)
		return
	}

	io.Copy(rw, buf)
}

func (s *Server) renderError(
	ctx context.Context, rw gemini.ResponseWriter, fmtStr string, args ...any,
) {
	fullErrPage := fmt.Errorf(fmtStr, args...)
	err := fullErrPage
	if errInner := errors.Unwrap(err); errInner != nil {
		err = errInner
	}

	s.logger.Warn(ctx, "User error", err)

	s.renderTpl(ctx, "error.gmi", rw, struct {
		Body string
	}{
		fullErrPage.Error(),
	})
}
