package tcpserver

import (
	"context"
	"errors"
	"log"
	"net"
	"sync"
)

type Handler func(ctx context.Context, conn net.Conn)

type Server struct {
	Addr    string
	Handler Handler
	Logger  *log.Logger
}

func New(addr string, handler Handler, logger *log.Logger) *Server {
	return &Server{
		Addr:    addr,
		Handler: handler,
		Logger:  logger,
	}
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}

	return s.Serve(ctx, listener)
}

func (s *Server) Serve(ctx context.Context, listener net.Listener) error {
	defer listener.Close()

	stopped := make(chan struct{})

	defer close(stopped)

	go func() {
		select {
		case <-ctx.Done():
			listener.Close()
		case <-stopped:
		}
	}()

	var clients sync.WaitGroup

	defer clients.Wait()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}

			return err
		}

		clients.Add(1)

		go func() {
			defer clients.Done()
			defer conn.Close()

			s.logf("подключение %s", conn.RemoteAddr())
			s.Handler(ctx, conn)
			s.logf("соединение %s закрыто", conn.RemoteAddr())
		}()
	}
}

func (s *Server) logf(format string, args ...any) {
	if s.Logger == nil {
		return
	}

	s.Logger.Printf(format, args...)
}
