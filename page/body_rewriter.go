package page

import (
	"bufio"
	"bytes"
	"io"
	"net/url"
)

type bodyRewriter struct {
	body    io.ReadCloser
	bodyBR  *bufio.Reader
	bodyBuf bytes.Buffer
	url     *url.URL
	err     error
	preFmt  bool
}

// NewBodyRewriter wraps the body of a gemtext document and rewrites all links
// such that they are relative to the given baseURL.
func NewBodyRewriter(body io.ReadCloser, baseURL *url.URL) io.ReadCloser {
	return &bodyRewriter{
		body:   body,
		bodyBR: bufio.NewReader(body),
		url:    baseURL,
	}
}

func (r *bodyRewriter) Close() error {
	return r.body.Close()
}

var (
	linkPrefix   = []byte("=>")
	preFmtPrefix = []byte("```")
)

func (r *bodyRewriter) Read(b []byte) (int, error) {
	for {
		if r.bodyBuf.Len() > 0 {
			return r.bodyBuf.Read(b)
		} else if r.err != nil {
			return 0, r.err
		}

		var line []byte
		line, r.err = r.bodyBR.ReadBytes('\n')

		if len(line) == 0 {
			continue
		}

		if bytes.HasPrefix(line, preFmtPrefix) {
			r.preFmt = !r.preFmt
			r.bodyBuf.Write(line)
			continue
		}

		if r.preFmt || !bytes.HasPrefix(line, linkPrefix) {
			r.bodyBuf.Write(line)
			continue
		}

		lineTrimmed := bytes.TrimPrefix(line, linkPrefix)
		// This is cutting off spaces on the right side which we're not going to
		// get back, and so theoretically changing the intended line output. But
		// I doubt it would ever matter.
		lineTrimmed = bytes.TrimSpace(lineTrimmed)

		var urlB, rest []byte
		if i := bytes.IndexAny(lineTrimmed, " \t"); i > -1 {
			urlB, rest = lineTrimmed[:i], lineTrimmed[i:]
		} else {
			urlB = lineTrimmed
		}

		u, err := url.Parse(string(urlB))
		if err != nil {
			r.bodyBuf.Write(line)
			continue
		}

		u = r.url.ResolveReference(u)
		r.bodyBuf.Write(linkPrefix)
		r.bodyBuf.WriteByte(' ')
		r.bodyBuf.WriteString(u.String())
		r.bodyBuf.Write(rest)
		r.bodyBuf.WriteByte('\n')
		continue
	}
}
