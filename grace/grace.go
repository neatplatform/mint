// Package grace coordinates client connections, server startup, retries, and graceful shutdown.
package grace

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	successCode = 0
	errorCode   = 1

	defaultMaxRetry = 5
	maxMaxRetry     = 10

	minGracePeriod     = 10 * time.Second
	defaultGracePeriod = 30 * time.Second
)

var (
	logger      Logger
	clients     []Client
	servers     []Server
	maxRetry    int
	gracePeriod time.Duration
)

func init() {
	logger = new(voidLogger)
	clients = make([]Client, 0)
	servers = make([]Server, 0)
	maxRetry = defaultMaxRetry
	gracePeriod = defaultGracePeriod
}

// Logger is a simple interface for logging.
type Logger interface {
	Infof(string, ...any)
	Errorf(string, ...any)
}

type voidLogger struct{}

func (l *voidLogger) Infof(string, ...any)  {}
func (l *voidLogger) Errorf(string, ...any) {}

// Client represents a dependency that connects on startup and disconnects during shutdown.
type Client interface {
	fmt.Stringer
	Connect(context.Context) error
	Disconnect(context.Context) error
}

// Server represents a service that starts serving and shuts down gracefully.
type Server interface {
	fmt.Stringer
	ListenAndServe() error
	Shutdown(context.Context) error
}

// SetLogger enables logging.
func SetLogger(l Logger) {
	if l != nil {
		logger = l
	}
}

// RegisterClient registers clients to connect on startup and disconnect during shutdown.
func RegisterClient(c ...Client) {
	clients = append(clients, c...)
}

// RegisterServer registers servers to start and shut down gracefully.
func RegisterServer(s ...Server) {
	servers = append(servers, s...)
}

// SetMaxRetry sets the maximum number of client connection retries.
// Zero disables retries. Values below 0 are treated as 0, and values above 10 are capped at 10.
// The default is 5.
func SetMaxRetry(n int) {
	switch {
	case n < 0:
		n = 0
	case n > maxMaxRetry:
		n = maxMaxRetry
	}

	maxRetry = n
}

// SetGracePeriod sets how long shutdown can take for servers and clients.
// If the grace period expires, the process terminates ungracefully.
// Values below 10 seconds are raised to 10 seconds.
func SetGracePeriod(d time.Duration) {
	if d < minGracePeriod {
		d = minGracePeriod
	}

	gracePeriod = d
}

func pow2(exponent int) int {
	r := 1
	for n := 0; n < exponent; n++ {
		r *= 2
	}
	return r
}

// connectWithRetry tries to run a connect function successfully with exponential backoff.
// It stops retrying if the context is cancelled.
//
//	Example: with maxRetry = 5 --> 0s, 1s, 2s, 4s, 8s, 16s
func connectWithRetry(ctx context.Context, c Client, retries int) error {
	err := c.Connect(ctx)
	if err == nil {
		logger.Infof("Client connected successfully: %s", c)
		return nil
	}

	if retries == 0 {
		logger.Errorf("Failed to connect client: %s: %s", c, err)
		return err
	}

	logger.Infof("Retrying connecting client: %s", c)
	factor := pow2(maxRetry - retries)
	backoff := time.Duration(factor) * time.Second

	timer := time.NewTimer(backoff)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		logger.Errorf("Stopped retrying to connect client: %s: %s", c, ctx.Err())
		return err
	case <-timer.C:
	}

	return connectWithRetry(ctx, c, retries-1)
}

// terminateGracefully shuts down servers (if serversStarted is true) and disconnects clients.
func terminateGracefully(ctx context.Context, serversStarted bool) error {
	group := new(errgroup.Group)

	// Preserve values from the original context while detaching it from cancellation and deadlines,
	// allowing graceful shutdown within the specified grace period.
	// Context values such as loggers, tracers, spans remain available to the Shutdown and Disconnect methods.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), gracePeriod)
	defer cancel()

	// Gracefully shutting down servers.
	if serversStarted {
		for _, s := range servers {
			s := s // https://golang.org/doc/faq#closures_and_goroutines
			group.Go(func() error {
				if err := s.Shutdown(ctx); err != nil {
					logger.Errorf("Failed to shutdown server: %s: %s", s, err)
					return err
				}
				logger.Infof("Server gracefully shutdown: %s", s)
				return nil
			})
		}
	}

	// Gracefully disconnecting clients
	for _, c := range clients {
		c := c // https://golang.org/doc/faq#closures_and_goroutines
		group.Go(func() error {
			if err := c.Disconnect(ctx); err != nil {
				logger.Errorf("Failed to disconnect client: %s: %s", c, err)
				return err
			}
			logger.Infof("Client gracefully disconnected: %s", c)
			return nil
		})
	}

	// Wait for all servers and clients to gracefully terminate
	// Wait blocks until all functions have returned, then returns the first non-nil error (if any)
	if err := group.Wait(); err != nil {
		return err
	}

	logger.Infof("Gracefully Terminated!")
	return nil
}

// StartAndWait connects all registered clients, starts all registered servers, and
// blocks until shutdown is triggered.
//
// The context is passed to each client's Connect method.
// Cancelling the context stops connecting clients or, once servers are running, triggers a graceful shutdown.
//
// A graceful shutdown starts when:
//
//   - a client cannot connect after retries,
//   - a server returns an error,
//   - the context is cancelled, or
//   - the process receives SIGHUP, SIGINT, SIGQUIT, or SIGTERM.
//
// Shutdown is bounded by the grace period, even if the context is already cancelled.
// If a second shutdown signal arrives before shutdown completes, the process exits immediately with an error code.
//
// StartAndWait returns 0 after a graceful shutdown triggered by a signal or context cancellation, and a non-zero code otherwise.
func StartAndWait(ctx context.Context) int {
	clientGroup, clientCtx := errgroup.WithContext(ctx)

	// Start clients asynchronously.
	// If one client fails to connect, the context is cancelled for the remaining clients.
	for _, c := range clients {
		c := c // https://golang.org/doc/faq#closures_and_goroutines
		clientGroup.Go(func() error {
			return connectWithRetry(clientCtx, c, maxRetry)
		})
	}

	// Wait for all clients to successfully connect.
	// If at least one client fails to connect, we gracefully terminate all clients.
	if err := clientGroup.Wait(); err != nil {
		logger.Errorf("Initiating graceful termination due to client error: %s", err)
		_ = terminateGracefully(ctx, false)
		return errorCode
	}

	// Start servers asynchronously.
	// Server goroutines may outlive this function (ListenAndServe typically returns after Shutdown),
	// so the channel is buffered to never block them and they use their own copy of the logger.
	errCh := make(chan error, len(servers))
	for _, s := range servers {
		go func(s Server, l Logger) {
			l.Infof("Server starting to listen: %s", s)
			if err := s.ListenAndServe(); err != nil {
				l.Errorf("Error occurred for server: %s: %s", s, err)
				errCh <- err
			}
		}(s, logger)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh,
		syscall.SIGHUP,  // 1: Hangup signal (controlling terminal is closed)
		syscall.SIGINT,  // 2: Terminal interrupt signal (Ctrl+C)
		syscall.SIGQUIT, // 3: Terminal quit signal (Ctrl+\)
		syscall.SIGTERM, // 5: Termination signal (sent by Kubernetes for graceful termination)
	)
	defer signal.Stop(sigCh)

	// Waiting for a server error, a termination signal, or context cancellation
	select {
	case err := <-errCh:
		logger.Errorf("Initiating graceful termination due to server error: %s", err)
		_ = terminateGracefully(ctx, true)
		return errorCode

	case <-ctx.Done():
		logger.Infof("Initiating graceful termination: context done: %s", ctx.Err())
		if err := terminateGracefully(ctx, true); err != nil {
			return errorCode
		}
		return successCode

	case sig := <-sigCh:
		logger.Infof("Initiating graceful termination: signal received: %s", sig)

		go func() {
			sig := <-sigCh
			logger.Errorf("Terminating immediately: second signal received: %s", sig)
			os.Exit(1)
		}()

		if err := terminateGracefully(ctx, true); err != nil {
			return errorCode
		}

		return successCode
	}
}
