package main

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"code.betamike.com/mediocregopher/fumble-around/page"
	"code.betamike.com/mediocregopher/mediocre-go-lib/mctx"
	"code.betamike.com/mediocregopher/mediocre-go-lib/mlog"
)

func envToStringFlag(flag *string, envvar string) {
	v := os.Getenv(envvar)
	if v != "" {
		*flag = v
	}
}

//go:embed pages.txt
var pagesStr string

func main() {
	storeDir := flag.String("store-dir", "", "Path to directory which will be used for storage. If empty then a temporary directory will be created (envvar: FUMBLE_AROUND_STORE_DIR)")
	flag.Parse()

	envToStringFlag(storeDir, "FUMBLE_AROUND_STORE_DIR")

	var (
		ctx    = context.Background()
		logger = mlog.NewLogger(nil)
		err    error
	)

	var pageStore *page.SQLiteStore
	{
		path := filepath.Join(*storeDir, "page.sqlite")
		ctx := mctx.Annotate(ctx, "path", path)

		if pageStore, err = page.NewSQLiteStore(path); err != nil {
			logger.Error(ctx, "Failed to initialize page store", err)
			return
		}
		defer func() {
			if err := pageStore.Close(); err != nil {
				logger.Error(ctx, "Failed to gracefully clean up page store", err)
			}
		}()
	}

	r := bufio.NewReader(bytes.NewBufferString(pagesStr))
	for {
		line, err := r.ReadString('\n')
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			logger.Error(ctx, "Failed to read line", err)
			return
		}

		urlStr := strings.TrimSpace(line)
		ctx := mctx.Annotate(ctx, "url", urlStr)

		u, err := page.ParseURL(urlStr)
		if err != nil {
			logger.Error(ctx, "Failed to parse url", err)
			continue
		}

		id, err := pageStore.Submit(ctx, time.Now(), u)
		if err != nil {
			logger.Error(ctx, "Failed to submit url to page store", err)
			continue
		}

		ctx = mctx.Annotate(ctx, "id", id)
		logger.Info(ctx, "Page added to page store")
	}
}
