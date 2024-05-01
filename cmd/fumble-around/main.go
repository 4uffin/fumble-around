package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"code.betamike.com/mediocregopher/fumble-around/gmi"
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

func main() {
	storeDir := flag.String("store-dir", "", "Path to directory which will be used for storage. If empty then a temporary directory will be created (envvar: FUMBLE_AROUND_STORE_DIR)")
	addr := flag.String("addr", ":59650", "Address to listen on (envvar: FUMBLE_AROUND_ADDR)")
	hostname := flag.String("hostname", "fumble-around.localhost", "Hostname the service will serve itself on (envvar: FUMBLE_AROUND_HOSTNAME)")
	flag.Parse()

	envToStringFlag(storeDir, "FUMBLE_AROUND_STORE_DIR")
	envToStringFlag(addr, "FUMBLE_AROUND_ADDR")
	envToStringFlag(hostname, "FUMBLE_AROUND_HOSTNAME")

	var (
		ctx    = context.Background()
		logger = mlog.NewLogger(nil)
		err    error
	)

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	if *storeDir == "" {
		*storeDir, err = os.MkdirTemp("", "fumble-around-*")
		if err != nil {
			logger.Fatal(ctx, "Failed to create temporary storeDir", err)
		}
		ctx := mctx.Annotate(ctx, "storeDir", *storeDir)
		logger.Info(ctx, "Temporary storeDir created")
		defer func() {
			ctx := mctx.Annotate(ctx, "storeDir", *storeDir)
			logger.Info(ctx, "Cleaning up temporary store-dir")
			if err := os.RemoveAll(*storeDir); err != nil {
				logger.Error(ctx, "Failed to clean up temporary store-dir", err)
			}
		}()
	}

	var pageStore *page.SQLiteStore
	{
		logger := logger.WithNamespace("page-store")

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

	{
		logger := logger.WithNamespace("gmi")

		certDirPath := filepath.Join(*storeDir, "certs")
		ctx := mctx.Annotate(ctx, "certDirPath", certDirPath)
		logger.Info(ctx, "Initializing certDirPath")
		if err := os.MkdirAll(certDirPath, 0700); err != nil {
			logger.Error(ctx, "Failed to create certDirPath", err)
		}

		ctx = mctx.Annotate(ctx, "addr", *addr, "hostname", *hostname)

		srv, err := gmi.NewServer(
			ctx, logger, *addr, certDirPath, *hostname, pageStore,
		)
		if err != nil {
			logger.Error(ctx, "Failed to start server", err)
			return
		}

		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			logger.Info(ctx, "Shutting down server")
			if err := srv.Shutdown(ctx); err != nil {
				logger.Error(ctx, "Failed to cleanly shutdown server", err)
			}
		}()
	}

	<-ctx.Done()
	logger.Info(ctx, "Interrupt received, gracefully shutting down")
}
