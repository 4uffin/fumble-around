package gmi

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"code.betamike.com/mediocregopher/mediocre-go-lib/mctx"
	"code.betamike.com/mediocregopher/mediocre-go-lib/mlog"
	"git.sr.ht/~adnano/go-gemini"
	"git.sr.ht/~adnano/go-gemini/certificate"
)

// Server manages the gemini server which serves the fumble-around service.
type Server struct {
	addr   string
	server *gemini.Server
	wg     sync.WaitGroup
}

// NewServer returns a Server instance which is listening on the given address
// and which will use the given directory to create/manage TLS certificates for
// the given hostname.
//
// If addr's port is 0 then one will be randomly chosen.
func NewServer(
	ctx context.Context, logger *mlog.Logger,
	addr, certDirPath, hostname string,
) (
	*Server, error,
) {
	certStore := new(certificate.Store)
	if err := certStore.Load(certDirPath); err != nil {
		return nil, fmt.Errorf("loading certificate directory: %w", err)
	}
	certStore.Register(hostname)

	l, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("creating tcp listener: %w", err)
	}

	ctx = mctx.Annotate(ctx, "addr", addr)
	logger.Info(ctx, "Initializing gemini server")

	s := &Server{
		addr: l.Addr().String(),
		server: &gemini.Server{
			Handler:        nil, // TODO
			ReadTimeout:    10 * time.Second,
			WriteTimeout:   10 * time.Second,
			GetCertificate: certStore.Get,
		},
	}

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		err := s.server.Serve(context.Background(), l)
		if err != nil && !errors.Is(err, context.Canceled) {
			logger.Fatal(ctx, "Failed to serve gemini server connection", err)
		}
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
