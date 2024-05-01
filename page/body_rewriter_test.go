package page

import (
	"bytes"
	"io"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBodyRewriter(t *testing.T) {
	baseURL, err := url.Parse("gemini://base.com/dir/file")
	require.NoError(t, err)

	body := `
This isn't a link

=> foo.txt
=> bar.txt With text
=> somedir/baz.txt
=> /somedir/biz.txt What
=> /buz.txt

` + "```\n=> /bez.txt\nAnything else```" + `

=> https://example.com/bez.txt
`

	want := `
This isn't a link

=> gemini://base.com/dir/foo.txt
=> gemini://base.com/dir/bar.txt With text
=> gemini://base.com/dir/somedir/baz.txt
=> gemini://base.com/somedir/biz.txt What
=> gemini://base.com/buz.txt

` + "```\n=> /bez.txt\nAnything else```" + `

=> https://example.com/bez.txt
`

	rewriter := NewBodyRewriter(
		io.NopCloser(bytes.NewBufferString(body)),
		baseURL,
	)

	got, err := io.ReadAll(rewriter)
	assert.NoError(t, rewriter.Close())
	assert.NoError(t, err)
	assert.Equal(t, want, string(got))
}
