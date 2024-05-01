package gmi

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"text/template"
	"time"

	"code.betamike.com/mediocregopher/fumble-around/page"
	"code.betamike.com/mediocregopher/mediocre-go-lib/mlog"
	"git.sr.ht/~adnano/go-gemini"
	"git.sr.ht/~adnano/go-gemini/certificate"
)

// Server manages the gemini server which serves the fumble-around service.
type Server struct {
	logger    *mlog.Logger
	pageStore page.Store

	server *gemini.Server
	wg     sync.WaitGroup

	tpls         *template.Template
	geminiClient *gemini.Client
}

type errorLogWrapper struct {
	ctx    context.Context
	logger *mlog.Logger
}

func (l errorLogWrapper) Printf(fmtStr string, args ...any) {
	err := fmt.Errorf(fmtStr, args...)
	l.logger.Error(l.ctx, "Internal error in gemini server library", err)
}

// NewServer returns a Server instance which is listening on the given address
// and which will use the given directory to create/manage TLS certificates for
// the given hostname.
func NewServer(
	ctx context.Context,
	logger *mlog.Logger,
	addr, certDirPath, hostname string,
	pageStore page.Store,
) (
	*Server, error,
) {
	rand.Seed(time.Now().UnixNano())

	certStore := new(certificate.Store)
	if err := certStore.Load(certDirPath); err != nil {
		return nil, fmt.Errorf("loading certificate directory: %w", err)
	}
	certStore.Register(hostname)

	s := &Server{
		logger:    logger,
		pageStore: pageStore,
		server: &gemini.Server{
			Addr:           addr,
			ReadTimeout:    10 * time.Second,
			WriteTimeout:   10 * time.Second,
			GetCertificate: certStore.Get,
			ErrorLog:       errorLogWrapper{ctx, logger},
		},
		geminiClient: new(gemini.Client),
	}

	if err := s.loadTpls(); err != nil {
		return nil, fmt.Errorf("loading templates: %w", err)
	}

	s.server.Handler = s.newHandler()

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		logger.Info(ctx, "Serving requests")
		err := s.server.ListenAndServe(context.Background())
		if err != nil && !errors.Is(err, context.Canceled) {
			logger.Fatal(ctx, "Failed to serve gemini server connection", err)
		}
		logger.Info(ctx, "Stopped serving requests")
	}()

	return s, nil
}

// Shutdown gracefully stops the Server, or returns an error if the context is
// canceled.
func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.server.Shutdown(ctx); err != nil {
		return err
	}
	s.wg.Wait()
	return nil
}

func (s *Server) serverSideError(
	ctx context.Context, rw gemini.ResponseWriter, fmtStr string, args ...any,
) {
	err := fmt.Errorf(fmtStr, args...)
	s.logger.Error(ctx, "Server-side error", err)
	rw.WriteHeader(
		gemini.StatusTemporaryFailure,
		"There was an unexpected error on the server, please try again later",
	)
}

func (s *Server) indexHandler(
	ctx context.Context, rw gemini.ResponseWriter, r *gemini.Request,
) {
	now := time.Now()
	stats, err := s.pageStore.GetStatistics(ctx, now)
	if err != nil {
		s.serverSideError(ctx, rw, "getting stats: %w", err)
		return
	}

	s.renderTpl(ctx, "index.gmi", rw, struct {
		page.Statistics
		LastSubmissionString string
	}{
		Statistics:           stats,
		LastSubmissionString: now.Sub(stats.LastSubmission).Truncate(time.Minute).String(),
	})
}

func (s *Server) newHandler() gemini.Handler {
	mux := new(gemini.Mux)
	mux.HandleFunc("/", s.indexHandler)
	mux.HandleFunc("/index.gmi", s.indexHandler)
	mux.HandleFunc("/pages/submit.gmi", s.pagesSubmitHandler)
	mux.HandleFunc("/pages/next.gmi", s.pagesNextHandler)

	h := gemini.Handler(mux)
	h = s.logReqMiddleware(h)
	return h
}
