package grace

import (
	"context"
	"errors"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSetLogger(t *testing.T) {
	orig := logger
	defer func() {
		logger = orig
	}()

	t.Run("Nil", func(t *testing.T) {
		SetLogger(nil)

		assert.Equal(t, orig, logger)
	})

	t.Run("OK", func(t *testing.T) {
		l := new(fakeLogger)
		SetLogger(l)

		assert.Equal(t, l, logger)
	})
}

func TestRegisterClient(t *testing.T) {
	clients = nil

	c1 := new(SpyClient)
	c2 := new(SpyClient)
	RegisterClient(c1, c2)

	assert.Equal(t, []Client{c1, c2}, clients)
}

func TestRegisterServer(t *testing.T) {
	servers = nil

	s1 := new(SpyServer)
	s2 := new(SpyServer)
	RegisterServer(s1, s2)

	assert.Equal(t, []Server{s1, s2}, servers)
}

func TestSetMaxRetry(t *testing.T) {
	defer func() {
		maxRetry = defaultMaxRetry
	}()

	tests := []struct {
		name             string
		n                int
		expectedMaxRetry int
	}{
		{"Negative", -1, 0},
		{"Zero", 0, 0},
		{"OK", 10, 10},
		{"Max", maxMaxRetry, maxMaxRetry},
		{"AboveMax", maxMaxRetry + 1, maxMaxRetry},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			SetMaxRetry(tc.n)

			assert.Equal(t, tc.expectedMaxRetry, maxRetry)
		})
	}
}

func TestSetGracePeriod(t *testing.T) {
	defer func() {
		gracePeriod = defaultGracePeriod
	}()

	tests := []struct {
		name                string
		d                   time.Duration
		expectedGracePeriod time.Duration
	}{
		{"Negative", -2 * time.Second, minGracePeriod},
		{"Zero", 0, minGracePeriod},
		{"OK", 10 * time.Second, 10 * time.Second},
		{"AboveDefault", time.Minute, time.Minute},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			SetGracePeriod(tc.d)

			assert.Equal(t, tc.expectedGracePeriod, gracePeriod)
		})
	}
}

func TestConnectWithRetry(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name          string
		ctx           context.Context
		maxRetry      int
		client        Client
		retries       int
		expectedError error
	}{
		{
			name:     "Successful",
			ctx:      context.Background(),
			maxRetry: 2,
			client: &SpyClient{
				ConnectCalls: []ConnectCall{
					{OutError: nil},
				},
			},
			retries:       1,
			expectedError: nil,
		},
		{
			name:     "NoRetryLeft",
			ctx:      context.Background(),
			maxRetry: 2,
			client: &SpyClient{
				ConnectCalls: []ConnectCall{
					{OutError: errors.New("failed to connect")},
				},
			},
			retries:       0,
			expectedError: errors.New("failed to connect"),
		},
		{
			name:     "SuccessfulAfterRetury",
			ctx:      context.Background(),
			maxRetry: 2,
			client: &SpyClient{
				ConnectCalls: []ConnectCall{
					{OutError: errors.New("failed to connect")},
					{OutError: errors.New("failed to connect")},
					{OutError: nil},
				},
			},
			retries:       2,
			expectedError: nil,
		},
		{
			name:     "ContextCancelled",
			ctx:      canceled,
			maxRetry: 2,
			client: &SpyClient{
				ConnectCalls: []ConnectCall{
					{OutError: errors.New("failed to connect")},
				},
			},
			retries:       2,
			expectedError: errors.New("failed to connect"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logger = new(voidLogger)
			maxRetry = tc.maxRetry

			err := connectWithRetry(tc.ctx, tc.client, tc.retries)

			assert.Equal(t, tc.expectedError, err)
		})
	}
}

func TestTerminateGracefully(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name           string
		clients        []Client
		servers        []Server
		ctx            context.Context
		serversStarted bool
		expectedError  error
	}{
		{
			name: "ClientError",
			clients: []Client{
				&SpyClient{
					DisconnectCalls: []DisconnectCall{
						{OutError: errors.New("failed to disconnect")},
					},
				},
			},
			servers: []Server{
				&SpyServer{
					ShutdownCalls: []ShutdownCall{
						{OutError: nil},
					},
				},
			},
			ctx:            context.Background(),
			serversStarted: true,
			expectedError:  errors.New("failed to disconnect"),
		},
		{
			name: "ServerError",
			clients: []Client{
				&SpyClient{
					DisconnectCalls: []DisconnectCall{
						{OutError: nil},
					},
				},
			},
			servers: []Server{
				&SpyServer{
					ShutdownCalls: []ShutdownCall{
						{OutError: errors.New("failed to shutdown")},
					},
				},
			},
			ctx:            context.Background(),
			serversStarted: true,
			expectedError:  errors.New("failed to shutdown"),
		},
		{
			name: "ContextCancelled",
			clients: []Client{
				&SpyClient{
					DisconnectCalls: []DisconnectCall{
						{OutError: nil},
					},
				},
			},
			servers: []Server{
				&SpyServer{
					ShutdownCalls: []ShutdownCall{
						{OutError: nil},
					},
				},
			},
			ctx:            canceled,
			serversStarted: true,
			expectedError:  nil,
		},
		{
			name: "ClientAndServerSuccessful",
			clients: []Client{
				&SpyClient{
					DisconnectCalls: []DisconnectCall{
						{OutError: nil},
					},
				},
			},
			servers: []Server{
				&SpyServer{
					ShutdownCalls: []ShutdownCall{
						{OutError: nil},
					},
				},
			},
			ctx:            context.Background(),
			serversStarted: true,
			expectedError:  nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logger = new(voidLogger)
			clients = tc.clients
			servers = tc.servers
			maxRetry = 1
			gracePeriod = time.Second

			err := terminateGracefully(tc.ctx, tc.serversStarted)

			assert.Equal(t, tc.expectedError, err)
		})
	}
}

func TestStartAndWait(t *testing.T) {
	tests := []struct {
		name         string
		clients      []Client
		servers      []Server
		ctx          context.Context
		cancel       bool
		signal       os.Signal
		expectedCode int
	}{
		{
			name: "ClientFailsToConnect",
			clients: []Client{
				&SpyClient{
					ConnectCalls: []ConnectCall{
						{OutError: errors.New("failed to connect")},
					},
					DisconnectCalls: []DisconnectCall{
						{OutError: nil},
					},
				},
			},
			servers:      []Server{},
			ctx:          context.Background(),
			expectedCode: errorCode,
		},
		{
			name: "ServerFailsToListen",
			clients: []Client{
				&SpyClient{
					ConnectCalls: []ConnectCall{
						{OutError: nil},
					},
					DisconnectCalls: []DisconnectCall{
						{OutError: nil},
					},
				},
			},
			servers: []Server{
				&SpyServer{
					ListenAndServeCalls: []ListenAndServeCall{
						{OutError: errors.New("failed to listen")},
					},
					ShutdownCalls: []ShutdownCall{
						{OutError: nil},
					},
				},
			},
			ctx:          context.Background(),
			expectedCode: errorCode,
		},
		{
			name: "ContextCancelled",
			clients: []Client{
				&SpyClient{
					ConnectCalls: []ConnectCall{
						{OutError: nil},
					},
					DisconnectCalls: []DisconnectCall{
						{OutError: nil},
					},
				},
			},
			servers: []Server{
				&SpyServer{
					ListenAndServeCalls: []ListenAndServeCall{
						{OutError: nil},
					},
					ShutdownCalls: []ShutdownCall{
						{OutError: nil},
					},
				},
			},
			ctx:          context.Background(),
			cancel:       true,
			expectedCode: successCode,
		},
		{
			name: "SuccessfulGracefulTermination",
			clients: []Client{
				&SpyClient{
					ConnectCalls: []ConnectCall{
						{OutError: nil},
					},
					DisconnectCalls: []DisconnectCall{
						{OutError: nil},
					},
				},
			},
			servers: []Server{
				&SpyServer{
					ListenAndServeCalls: []ListenAndServeCall{
						{OutError: nil},
					},
					ShutdownCalls: []ShutdownCall{
						{OutError: nil},
					},
				},
			},
			ctx:          context.Background(),
			signal:       syscall.SIGTERM,
			expectedCode: successCode,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logger = new(voidLogger)
			clients = tc.clients
			servers = tc.servers
			maxRetry = 0
			gracePeriod = time.Second

			// Get current process
			proc, err := os.FindProcess(os.Getpid())
			assert.NoError(t, err)

			ctx, cancel := context.WithCancel(tc.ctx)
			defer cancel()

			if tc.cancel {
				go func() {
					time.Sleep(50 * time.Millisecond)
					cancel()
				}()
			}

			if tc.signal != nil {
				go func() {
					time.Sleep(50 * time.Millisecond)
					_ = proc.Signal(tc.signal)
				}()
			}

			code := StartAndWait(ctx)

			assert.Equal(t, tc.expectedCode, code)
		})
	}
}

// -------------------------------------------------- Test Doubles --------------------------------------------------

type fakeLogger struct{}

func (l *fakeLogger) Infof(string, ...any)  {}
func (l *fakeLogger) Errorf(string, ...any) {}

type (
	SpyClient struct {
		StringOutString string

		ConnectIndex int
		ConnectCalls []ConnectCall

		DisconnectIndex int
		DisconnectCalls []DisconnectCall
	}

	ConnectCall struct {
		InCtx    context.Context
		OutError error
	}

	DisconnectCall struct {
		InCtx    context.Context
		OutError error
	}
)

func (s *SpyClient) String() string {
	return s.StringOutString
}

func (s *SpyClient) Connect(ctx context.Context) error {
	if s.ConnectIndex >= len(s.ConnectCalls) {
		panic("Connect called more times than expected")
	}

	i := s.ConnectIndex
	s.ConnectIndex++

	s.ConnectCalls[i].InCtx = ctx

	return s.ConnectCalls[i].OutError
}

func (s *SpyClient) Disconnect(ctx context.Context) error {
	if s.DisconnectIndex >= len(s.DisconnectCalls) {
		panic("Disconnect called more times than expected")
	}

	i := s.DisconnectIndex
	s.DisconnectIndex++

	s.DisconnectCalls[i].InCtx = ctx

	return s.DisconnectCalls[i].OutError
}

type (
	SpyServer struct {
		StringOutString string

		ListenAndServeIndex int
		ListenAndServeCalls []ListenAndServeCall

		ShutdownIndex int
		ShutdownCalls []ShutdownCall
	}

	ListenAndServeCall struct {
		OutError error
	}

	ShutdownCall struct {
		InCtx    context.Context
		OutError error
	}
)

func (s *SpyServer) String() string {
	return s.StringOutString
}

func (s *SpyServer) ListenAndServe() error {
	if s.ListenAndServeIndex >= len(s.ListenAndServeCalls) {
		panic("ListenAndServe called more times than expected")
	}

	i := s.ListenAndServeIndex
	s.ListenAndServeIndex++

	return s.ListenAndServeCalls[i].OutError
}

func (s *SpyServer) Shutdown(ctx context.Context) error {
	if s.ShutdownIndex >= len(s.ShutdownCalls) {
		panic("Shutdown called more times than expected")
	}

	i := s.ShutdownIndex
	s.ShutdownIndex++

	s.ShutdownCalls[i].InCtx = ctx

	return s.ShutdownCalls[i].OutError
}
