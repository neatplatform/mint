package grpc

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/wrapperspb"

	grpccodes "google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"

	"github.com/neatplatform/mint/telemetry"
)

func TestNewServerMetrics(t *testing.T) {
	meter := noop.NewMeterProvider().Meter("")
	metrics := newServerMetrics(meter)

	assert.NotNil(t, metrics)
	assert.NotNil(t, metrics.panics)
	assert.NotNil(t, metrics.total)
	assert.NotNil(t, metrics.inflight)
	assert.NotNil(t, metrics.duration)
	assert.NotNil(t, metrics.reqSize)
	assert.NotNil(t, metrics.respSize)
	assert.NotNil(t, metrics.reqMsgCount)
	assert.NotNil(t, metrics.respMsgCount)
}

func TestNewServerInterceptor(t *testing.T) {
	tests := []struct {
		name  string
		probe telemetry.Probe
		opts  Options
	}{
		{
			name:  "WithDefaultOptions",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
		},
		{
			name:  "WithCustomOptions",
			probe: telemetry.NewNoopProbe(),
			opts: Options{
				ExcludeMethods: []string{
					"CheckHealth",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			i := NewServerInterceptor(tc.probe, tc.opts)

			assert.NotNil(t, i)
			assert.NotNil(t, i.metrics)
			assert.Same(t, tc.probe, i.probe)
			assert.Equal(t, tc.opts, i.opts)
		})
	}
}

func TestServerInterceptor_Unary(t *testing.T) {
	tests := []struct {
		name                string
		probe               telemetry.Probe
		opts                Options
		ctx                 context.Context
		req                 any
		info                *grpc.UnaryServerInfo
		handler             grpc.UnaryHandler
		expectObservation   bool
		expectedError       string
		expectedCode        grpccodes.Code
		expectedResponse    any
		expectedRequestUUID string
		expectedCallerName  string
	}{
		{
			name:  "InvalidFullMethod",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			ctx:   context.Background(),
			req:   wrapperspb.String("request"),
			info:  &grpc.UnaryServerInfo{},
			handler: func(context.Context, any) (any, error) {
				time.Sleep(time.Millisecond)
				return wrapperspb.String("response"), nil
			},
			expectObservation: false,
			expectedError:     "",
			expectedCode:      grpccodes.OK,
			expectedResponse:  wrapperspb.String("response"),
		},
		{
			name:  "WithExcludeMethods",
			probe: telemetry.NewNoopProbe(),
			opts: Options{
				ExcludeMethods: []string{"CheckHealth"},
			},
			ctx:  context.Background(),
			req:  wrapperspb.String("request"),
			info: &grpc.UnaryServerInfo{FullMethod: "/myapp.v1.UserService/CheckHealth"},
			handler: func(context.Context, any) (any, error) {
				time.Sleep(time.Millisecond)
				return wrapperspb.String("OK"), nil
			},
			expectObservation: false,
			expectedError:     "",
			expectedCode:      grpccodes.OK,
			expectedResponse:  wrapperspb.String("OK"),
		},
		{
			name:  "HandlerPanics",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			ctx:   context.Background(),
			req:   wrapperspb.String("request"),
			info:  &grpc.UnaryServerInfo{FullMethod: "/myapp.v1.UserService/GetUser"},
			handler: func(context.Context, any) (any, error) {
				time.Sleep(time.Millisecond)
				panic("something went wrong")
			},
			expectObservation: true,
			expectedError:     "rpc error: code = Internal desc = panic: something went wrong",
			expectedCode:      grpccodes.Internal,
			expectedResponse:  nil,
		},
		{
			name:  "HandlerFails_WithGenericError",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			ctx:   context.Background(),
			req:   wrapperspb.String("request"),
			info:  &grpc.UnaryServerInfo{FullMethod: "/myapp.v1.UserService/GetUser"},
			handler: func(context.Context, any) (any, error) {
				time.Sleep(time.Millisecond)
				return nil, errors.New("error on retrieving data")
			},
			expectObservation: true,
			expectedError:     "error on retrieving data",
			expectedCode:      grpccodes.Unknown,
			expectedResponse:  nil,
		},
		{
			name:  "HandlerFails_WithGRPCError",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			ctx:   context.Background(),
			req:   wrapperspb.String("request"),
			info:  &grpc.UnaryServerInfo{FullMethod: "/myapp.v1.UserService/GetUser"},
			handler: func(context.Context, any) (any, error) {
				time.Sleep(time.Millisecond)
				return nil, grpcstatus.Error(grpccodes.Unauthenticated, "user is not authenticated")
			},
			expectObservation: true,
			expectedError:     "rpc error: code = Unauthenticated desc = user is not authenticated",
			expectedCode:      grpccodes.Unauthenticated,
			expectedResponse:  nil,
		},
		{
			name:  "HandlerSucceeds",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			ctx:   context.Background(),
			req:   wrapperspb.String("request"),
			info:  &grpc.UnaryServerInfo{FullMethod: "/myapp.v1.UserService/GetUser"},
			handler: func(context.Context, any) (any, error) {
				time.Sleep(time.Millisecond)
				return wrapperspb.String("response"), nil
			},
			expectObservation: true,
			expectedError:     "",
			expectedCode:      grpccodes.OK,
			expectedResponse:  wrapperspb.String("response"),
		},
		{
			name:  "HandlerSucceeds_WithRequestMetadata",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			ctx: metadata.NewIncomingContext(context.Background(), metadata.Pairs(
				"x-request-uuid", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
				"x-caller-name", "test-client",
			)),
			req:  wrapperspb.String("request"),
			info: &grpc.UnaryServerInfo{FullMethod: "/myapp.v1.UserService/GetUser"},
			handler: func(context.Context, any) (any, error) {
				time.Sleep(time.Millisecond)
				return wrapperspb.String("response"), nil
			},
			expectObservation:   true,
			expectedError:       "",
			expectedCode:        grpccodes.OK,
			expectedResponse:    wrapperspb.String("response"),
			expectedRequestUUID: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			expectedCallerName:  "test-client",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			i := NewServerInterceptor(tc.probe, tc.opts)
			assert.NotNil(t, i)

			var gotReq any
			var uuidFromCtx, uuidFromMD, callerFromMD string

			// Capture values seen inside the handler for assertions.
			wrappedHandler := func(ctx context.Context, req any) (any, error) {
				gotReq = req
				uuidFromCtx, _ = telemetry.UUIDFromContext(ctx)

				if tc.expectObservation {
					md, ok := metadata.FromIncomingContext(ctx)
					assert.True(t, ok)

					uuidFromMD = md.Get(requestUUIDKey)[0]
					callerFromMD = md.Get(callerNameKey)[0]
				}

				assert.NotNil(t, telemetry.LoggerFromContext(ctx))
				assert.NotNil(t, telemetry.MeterFromContext(ctx))
				assert.NotNil(t, telemetry.TracerFromContext(ctx))

				return tc.handler(ctx, req)
			}

			// Stub the grpc.SetHeader call.
			SpyServerTransportStream := &SpyServerTransportStream{
				SetHeaderCalls: []SpyServerTransportStream_SetHeaderCall{
					{OutError: nil},
				},
			}
			ctx := grpc.NewContextWithServerTransportStream(tc.ctx, SpyServerTransportStream)

			res, err := i.Unary()(ctx, tc.req, tc.info, wrappedHandler)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}

			assert.Equal(t, tc.expectedCode, grpcstatus.Code(err))
			assertEqualProtoMessages(t, tc.expectedResponse, res)
			assert.Equal(t, tc.req, gotReq)

			if tc.expectObservation {
				// Verify a valid request UUID is generated/preserved and propagated.
				uuidFromResp := SpyServerTransportStream.SetHeaderCalls[0].InMD.Get(requestUUIDKey)[0]

				_, err := uuid.Parse(uuidFromResp)
				assert.NoError(t, err)

				assert.Equal(t, uuidFromResp, uuidFromCtx)
				assert.Equal(t, uuidFromResp, uuidFromMD)

				if tc.expectedRequestUUID != "" {
					assert.Equal(t, tc.expectedRequestUUID, uuidFromResp)
				}

				// Verify the caller name is propagated if present on the request.
				callerFromResp := SpyServerTransportStream.SetHeaderCalls[0].InMD.Get(callerNameKey)[0]
				assert.Equal(t, callerFromResp, callerFromMD)

				if tc.expectedCallerName == "" {
					assert.Equal(t, defaultCallerName, callerFromResp)
				} else {
					assert.Equal(t, tc.expectedCallerName, callerFromResp)
				}
			}

			assert.NoError(t, tc.probe.Close(tc.ctx))
		})
	}
}

func assertEqualProtoMessages(t *testing.T, expected, actual any) {
	t.Helper()

	if expected == nil && actual == nil {
		return
	}

	if expected == nil || actual == nil {
		assert.Fail(t, "expected and actual must both be nil or both be non-nil")
		return
	}

	em, ok := expected.(proto.Message)
	assert.True(t, ok)
	am, ok := actual.(proto.Message)
	assert.True(t, ok)

	eb, err := proto.Marshal(em)
	assert.NoError(t, err)
	ab, err := proto.Marshal(am)
	assert.NoError(t, err)

	assert.Equal(t, eb, ab)
}

func TestServerInterceptor_Stream(t *testing.T) {
	tests := []struct {
		name                string
		probe               telemetry.Probe
		opts                Options
		srv                 any
		ss                  *SpyServerStream
		info                *grpc.StreamServerInfo
		handler             grpc.StreamHandler
		expectObservation   bool
		expectedError       string
		expectedCode        grpccodes.Code
		expectedRequestUUID string
		expectedCallerName  string
	}{
		{
			name:  "InvalidFullMethod",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			srv:   nil,
			ss: &SpyServerStream{
				ContextCalls: []SpyServerStream_ContextCall{
					{OutContext: context.Background()},
					{OutContext: context.Background()},
				},
				SendMsgCalls: []SpyServerStream_SendMsgCall{
					{OutError: nil},
					{OutError: nil},
				},
				RecvMsgCalls: []SpyServerStream_RecvMsgCall{
					{OutError: nil},
				},
			},
			info: &grpc.StreamServerInfo{},
			handler: func(srv any, stream grpc.ServerStream) error {
				time.Sleep(time.Millisecond)
				_ = stream.SendMsg(wrapperspb.String("part-1"))
				_ = stream.SendMsg(wrapperspb.String("part-2"))
				_ = stream.RecvMsg(&wrapperspb.StringValue{})
				return nil
			},
			expectObservation: false,
			expectedError:     "",
			expectedCode:      grpccodes.OK,
		},
		{
			name:  "WithExcludeMethods",
			probe: telemetry.NewNoopProbe(),
			opts: Options{
				ExcludeMethods: []string{"CheckHealth"},
			},
			srv: nil,
			ss: &SpyServerStream{
				ContextCalls: []SpyServerStream_ContextCall{
					{OutContext: context.Background()},
					{OutContext: context.Background()},
				},
				SendMsgCalls: []SpyServerStream_SendMsgCall{
					{OutError: nil},
				},
			},
			info: &grpc.StreamServerInfo{FullMethod: "/myapp.v1.FileService/CheckHealth"},
			handler: func(srv any, stream grpc.ServerStream) error {
				time.Sleep(time.Millisecond)
				_ = stream.SendMsg(wrapperspb.String("OK"))
				return nil
			},
			expectObservation: false,
			expectedError:     "",
			expectedCode:      grpccodes.OK,
		},
		{
			name:  "HandlerPanics",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			srv:   nil,
			ss: &SpyServerStream{
				SetHeaderCalls: []SpyServerStream_SetHeaderCall{
					{OutError: nil},
				},
				ContextCalls: []SpyServerStream_ContextCall{
					{OutContext: context.Background()},
				},
			},
			info: &grpc.StreamServerInfo{FullMethod: "/myapp.v1.FileService/Download"},
			handler: func(srv any, stream grpc.ServerStream) error {
				time.Sleep(time.Millisecond)
				panic("something went wrong")
			},
			expectObservation: true,
			expectedError:     "rpc error: code = Internal desc = panic: something went wrong",
			expectedCode:      grpccodes.Internal,
		},
		{
			name:  "HandlerFails_WithGenericError",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			srv:   nil,
			ss: &SpyServerStream{
				SetHeaderCalls: []SpyServerStream_SetHeaderCall{
					{OutError: nil},
				},
				ContextCalls: []SpyServerStream_ContextCall{
					{OutContext: context.Background()},
				},
			},
			info: &grpc.StreamServerInfo{FullMethod: "/myapp.v1.FileService/Download"},
			handler: func(srv any, stream grpc.ServerStream) error {
				time.Sleep(time.Millisecond)
				return errors.New("error on retrieving data")
			},
			expectObservation: true,
			expectedError:     "error on retrieving data",
			expectedCode:      grpccodes.Unknown,
		},
		{
			name:  "HandlerFails_WithGRPCError",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			srv:   nil,
			ss: &SpyServerStream{
				SetHeaderCalls: []SpyServerStream_SetHeaderCall{
					{OutError: nil},
				},
				ContextCalls: []SpyServerStream_ContextCall{
					{OutContext: context.Background()},
				},
			},
			info: &grpc.StreamServerInfo{FullMethod: "/myapp.v1.FileService/Download"},
			handler: func(srv any, stream grpc.ServerStream) error {
				time.Sleep(time.Millisecond)
				return grpcstatus.Error(grpccodes.Unauthenticated, "user is not authenticated")
			},
			expectObservation: true,
			expectedError:     "rpc error: code = Unauthenticated desc = user is not authenticated",
			expectedCode:      grpccodes.Unauthenticated,
		},
		{
			name:  "HandlerSucceeds",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			srv:   nil,
			ss: &SpyServerStream{
				SetHeaderCalls: []SpyServerStream_SetHeaderCall{
					{OutError: nil},
				},
				ContextCalls: []SpyServerStream_ContextCall{
					{OutContext: context.Background()},
				},
				SendMsgCalls: []SpyServerStream_SendMsgCall{
					{OutError: nil},
					{OutError: nil},
				},
				RecvMsgCalls: []SpyServerStream_RecvMsgCall{
					{OutError: nil},
				},
			},
			info: &grpc.StreamServerInfo{FullMethod: "/myapp.v1.FileService/Download"},
			handler: func(srv any, stream grpc.ServerStream) error {
				time.Sleep(time.Millisecond)
				_ = stream.SendMsg(wrapperspb.String("part-1"))
				_ = stream.SendMsg(wrapperspb.String("part-2"))
				_ = stream.RecvMsg(&wrapperspb.StringValue{})
				return nil
			},
			expectObservation: true,
			expectedError:     "",
			expectedCode:      grpccodes.OK,
		},
		{
			name:  "HandlerSucceeds_WithRequestMetadata",
			probe: telemetry.NewNoopProbe(),
			opts:  Options{},
			srv:   nil,
			ss: &SpyServerStream{
				SetHeaderCalls: []SpyServerStream_SetHeaderCall{
					{OutError: nil},
				},
				ContextCalls: []SpyServerStream_ContextCall{
					{
						OutContext: metadata.NewIncomingContext(context.Background(), metadata.Pairs(
							"x-request-uuid", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
							"x-caller-name", "test-client",
						)),
					},
				},
				SendMsgCalls: []SpyServerStream_SendMsgCall{
					{OutError: nil},
					{OutError: nil},
				},
				RecvMsgCalls: []SpyServerStream_RecvMsgCall{
					{OutError: nil},
				},
			},
			info: &grpc.StreamServerInfo{FullMethod: "/myapp.v1.UserService/GetUsers"},
			handler: func(srv any, stream grpc.ServerStream) error {
				time.Sleep(time.Millisecond)
				_ = stream.SendMsg(wrapperspb.String("part-1"))
				_ = stream.SendMsg(wrapperspb.String("part-2"))
				_ = stream.RecvMsg(&wrapperspb.StringValue{})
				return nil
			},
			expectObservation:   true,
			expectedError:       "",
			expectedCode:        grpccodes.OK,
			expectedRequestUUID: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			expectedCallerName:  "test-client",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			i := NewServerInterceptor(tc.probe, tc.opts)
			assert.NotNil(t, i)

			var uuidFromCtx, uuidFromMD, callerFromMD string

			// Capture values seen inside the handler for assertions.
			wrappedHandler := func(srv any, stream grpc.ServerStream) error {
				ctx := stream.Context()
				uuidFromCtx, _ = telemetry.UUIDFromContext(ctx)

				if tc.expectObservation {
					_, ok := stream.(*observableServerStream)
					assert.True(t, ok)

					md, ok := metadata.FromIncomingContext(ctx)
					assert.True(t, ok)

					uuidFromMD = md.Get(requestUUIDKey)[0]
					callerFromMD = md.Get(callerNameKey)[0]
				}

				assert.NotNil(t, telemetry.LoggerFromContext(ctx))
				assert.NotNil(t, telemetry.MeterFromContext(ctx))
				assert.NotNil(t, telemetry.TracerFromContext(ctx))

				return tc.handler(srv, stream)
			}

			err := i.Stream()(tc.srv, tc.ss, tc.info, wrappedHandler)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}

			assert.Equal(t, tc.expectedCode, grpcstatus.Code(err))

			if tc.expectObservation {
				// Verify a valid request UUID is generated/preserved and propagated.
				uuidFromResp := tc.ss.SetHeaderCalls[0].InMD.Get(requestUUIDKey)[0]

				_, err := uuid.Parse(uuidFromResp)
				assert.NoError(t, err)

				assert.Equal(t, uuidFromResp, uuidFromCtx)
				assert.Equal(t, uuidFromResp, uuidFromMD)

				if tc.expectedRequestUUID != "" {
					assert.Equal(t, tc.expectedRequestUUID, uuidFromResp)
				}

				// Verify the caller name is propagated if present on the request.
				callerFromResp := tc.ss.SetHeaderCalls[0].InMD.Get(callerNameKey)[0]
				assert.Equal(t, callerFromResp, callerFromMD)

				if tc.expectedCallerName == "" {
					assert.Equal(t, defaultCallerName, callerFromResp)
				} else {
					assert.Equal(t, tc.expectedCallerName, callerFromResp)
				}
			}

			assert.NoError(t, tc.probe.Close(context.Background()))
		})
	}
}

// -------------------------------------------------- Auxiliary Types --------------------------------------------------

func TestNewObservableServerStream(t *testing.T) {
	meter := noop.NewMeterProvider().Meter("")

	tests := []struct {
		name    string
		ctx     context.Context
		ss      grpc.ServerStream
		metrics *serverMetrics
		opts    metric.MeasurementOption
	}{
		{
			name:    "WithServerStream",
			ctx:     context.Background(),
			ss:      &SpyServerStream{},
			metrics: newServerMetrics(meter),
			opts: metric.WithAttributes(
				attribute.String("service", "echo-service"),
			),
		},
		{
			name: "WithObservableServerStream",
			ctx:  context.Background(),
			ss: &observableServerStream{
				ServerStream: &SpyServerStream{},
			},
			metrics: newServerMetrics(meter),
			opts: metric.WithAttributes(
				attribute.String("service", "echo-service"),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			oss := newObservableServerStream(tc.ctx, tc.ss, tc.metrics, tc.opts)

			assert.NotNil(t, oss)
			assert.NotNil(t, oss.ServerStream)
			assert.Equal(t, tc.ctx, oss.ctx)
			assert.Same(t, tc.metrics, oss.metrics)
			assert.Same(t, tc.opts, oss.opts)
		})
	}
}

func TestObservableServerStream_Context(t *testing.T) {
	tests := []struct {
		name            string
		s               *observableServerStream
		expectedContext context.Context
	}{
		{
			name: "WithoutExplicitContext",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					ContextCalls: []SpyServerStream_ContextCall{
						{OutContext: context.Background()},
					},
				},
			},
			expectedContext: context.Background(),
		},
		{
			name: "WithExplicitContext",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					ContextCalls: []SpyServerStream_ContextCall{
						{OutContext: context.Background()},
					},
				},
				ctx: context.WithValue(context.Background(), testContextKey("foo"), "bar"),
			},
			expectedContext: context.WithValue(context.Background(), testContextKey("foo"), "bar"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedContext, tc.s.Context())
		})
	}
}

func TestObservableServerStream_SetHeader(t *testing.T) {
	tests := []struct {
		name             string
		s                *observableServerStream
		md               metadata.MD
		expectedError    string
		expectedHeaderMD metadata.MD
	}{
		{
			name: "Success",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					SetHeaderCalls: []SpyServerStream_SetHeaderCall{
						{OutError: nil},
					},
				},
				headerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-served-by", "test-server-0"),
			expectedError: "",
			expectedHeaderMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
				metadata.Pairs("x-served-by", "test-server-0"),
			),
		},
		{
			name: "WithError",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					SetHeaderCalls: []SpyServerStream_SetHeaderCall{
						{OutError: errors.New("connection failed")},
					},
				},
				headerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-served-by", "test-server-0"),
			expectedError: "connection failed",
			expectedHeaderMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.s.SetHeader(tc.md)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}

			assert.Equal(t, tc.expectedHeaderMD, tc.s.headerMD)
		})
	}
}

func TestObservableServerStream_SendHeader(t *testing.T) {
	tests := []struct {
		name             string
		s                *observableServerStream
		md               metadata.MD
		expectedError    string
		expectedHeaderMD metadata.MD
	}{
		{
			name: "Success",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					SendHeaderCalls: []SpyServerStream_SendHeaderCall{
						{OutError: nil},
					},
				},
				headerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-served-by", "test-server-0"),
			expectedError: "",
			expectedHeaderMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
				metadata.Pairs("x-served-by", "test-server-0"),
			),
		},
		{
			name: "WithError",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					SendHeaderCalls: []SpyServerStream_SendHeaderCall{
						{OutError: errors.New("connection failed")},
					},
				},
				headerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-served-by", "test-server-0"),
			expectedError: "connection failed",
			expectedHeaderMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.s.SendHeader(tc.md)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}

			assert.Equal(t, tc.expectedHeaderMD, tc.s.headerMD)
		})
	}
}

func TestObservableServerStream_SetTrailer(t *testing.T) {
	tests := []struct {
		name              string
		s                 *observableServerStream
		md                metadata.MD
		expectedTrailerMD metadata.MD
	}{
		{
			name: "Success",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					SetTrailerCalls: []SpyServerStream_SetTrailerCall{
						{},
					},
				},
				trailerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md: metadata.Pairs("x-request-cost", "100"),
			expectedTrailerMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
				metadata.Pairs("x-request-cost", "100"),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.s.SetTrailer(tc.md)

			assert.Equal(t, tc.expectedTrailerMD, tc.s.trailerMD)
		})
	}
}

func TestObservableServerStream_SendMsg(t *testing.T) {
	meter := noop.NewMeterProvider().Meter("")

	tests := []struct {
		name          string
		s             *observableServerStream
		msg           any
		expectedError string
	}{
		{
			name: "Success",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					SendMsgCalls: []SpyServerStream_SendMsgCall{
						{OutError: nil},
					},
				},
				ctx:     context.Background(),
				metrics: newServerMetrics(meter),
			},
			msg: wrapperspb.String("Hello, World!"),
		},
		{
			name: "WithError_EOF",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					SendMsgCalls: []SpyServerStream_SendMsgCall{
						{OutError: io.EOF},
					},
				},
				ctx:     context.Background(),
				metrics: newServerMetrics(meter),
			},
			msg:           wrapperspb.String("Hello, World!"),
			expectedError: "EOF",
		},
		{
			name: "WithError",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					SendMsgCalls: []SpyServerStream_SendMsgCall{
						{OutError: errors.New("connection failed")},
					},
				},
				ctx:     context.Background(),
				metrics: newServerMetrics(meter),
			},
			msg:           wrapperspb.String("Hello, World!"),
			expectedError: "connection failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.s.SendMsg(tc.msg)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}
		})
	}
}

func TestObservableServerStream_RecvMsg(t *testing.T) {
	meter := noop.NewMeterProvider().Meter("")

	tests := []struct {
		name          string
		s             *observableServerStream
		msg           any
		expectedError string
	}{
		{
			name: "Success",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					RecvMsgCalls: []SpyServerStream_RecvMsgCall{
						{OutError: nil},
					},
				},
				ctx:     context.Background(),
				metrics: newServerMetrics(meter),
			},
			msg: &wrapperspb.StringValue{},
		},
		{
			name: "WithError_EOF",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					RecvMsgCalls: []SpyServerStream_RecvMsgCall{
						{OutError: io.EOF},
					},
				},
				ctx:     context.Background(),
				metrics: newServerMetrics(meter),
			},
			msg:           &wrapperspb.StringValue{},
			expectedError: "EOF",
		},
		{
			name: "WithError",
			s: &observableServerStream{
				ServerStream: &SpyServerStream{
					RecvMsgCalls: []SpyServerStream_RecvMsgCall{
						{OutError: errors.New("connection failed")},
					},
				},
				ctx:     context.Background(),
				metrics: newServerMetrics(meter),
			},
			msg:           &wrapperspb.StringValue{},
			expectedError: "connection failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.s.RecvMsg(tc.msg)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}
		})
	}
}

func TestObservableServerStream_Header(t *testing.T) {
	tests := []struct {
		name           string
		s              *observableServerStream
		expectedHeader metadata.MD
	}{
		{
			name:           "Empty",
			s:              &observableServerStream{},
			expectedHeader: metadata.MD{},
		},
		{
			name: "WithHeader",
			s: &observableServerStream{
				headerMD: metadata.Pairs("x-served-by", "test-server-0"),
			},
			expectedHeader: metadata.Pairs("x-served-by", "test-server-0"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedHeader, tc.s.Header())
		})
	}
}

func TestObservableServerStream_Trailer(t *testing.T) {
	tests := []struct {
		name            string
		s               *observableServerStream
		expectedTrailer metadata.MD
	}{
		{
			name:            "Empty",
			s:               &observableServerStream{},
			expectedTrailer: metadata.MD{},
		},
		{
			name: "WithTrailer",
			s: &observableServerStream{
				trailerMD: metadata.Pairs("x-request-cost", "100"),
			},
			expectedTrailer: metadata.Pairs("x-request-cost", "100"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedTrailer, tc.s.Trailer())
		})
	}
}

func TestNewObservableServerTransportStream(t *testing.T) {
	tests := []struct {
		name string
		s    grpc.ServerTransportStream
	}{
		{
			name: "WithServerTransportStream",
			s:    &SpyServerTransportStream{},
		},
		{
			name: "WithObservableServerTransportStream",
			s: &observableServerTransportStream{
				ServerTransportStream: &SpyServerTransportStream{},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			os := newObservableServerTransportStream(tc.s)

			assert.NotNil(t, os)
			assert.NotNil(t, os.ServerTransportStream)
		})
	}
}

func TestObservableServerTransportStream_SetHeader(t *testing.T) {
	tests := []struct {
		name             string
		s                *observableServerTransportStream
		md               metadata.MD
		expectedError    string
		expectedHeaderMD metadata.MD
	}{
		{
			name: "Success",
			s: &observableServerTransportStream{
				ServerTransportStream: &SpyServerTransportStream{
					SetHeaderCalls: []SpyServerTransportStream_SetHeaderCall{
						{OutError: nil},
					},
				},
				headerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-served-by", "test-server-0"),
			expectedError: "",
			expectedHeaderMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
				metadata.Pairs("x-served-by", "test-server-0"),
			),
		},
		{
			name: "WithError",
			s: &observableServerTransportStream{
				ServerTransportStream: &SpyServerTransportStream{
					SetHeaderCalls: []SpyServerTransportStream_SetHeaderCall{
						{OutError: errors.New("connection failed")},
					},
				},
				headerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-served-by", "test-server-0"),
			expectedError: "connection failed",
			expectedHeaderMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.s.SetHeader(tc.md)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}

			assert.Equal(t, tc.expectedHeaderMD, tc.s.headerMD)
		})
	}
}

func TestObservableServerTransportStream_SendHeader(t *testing.T) {
	tests := []struct {
		name             string
		s                *observableServerTransportStream
		md               metadata.MD
		expectedError    string
		expectedHeaderMD metadata.MD
	}{
		{
			name: "Success",
			s: &observableServerTransportStream{
				ServerTransportStream: &SpyServerTransportStream{
					SendHeaderCalls: []SpyServerTransportStream_SendHeaderCall{
						{OutError: nil},
					},
				},
				headerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-served-by", "test-server-0"),
			expectedError: "",
			expectedHeaderMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
				metadata.Pairs("x-served-by", "test-server-0"),
			),
		},
		{
			name: "WithError",
			s: &observableServerTransportStream{
				ServerTransportStream: &SpyServerTransportStream{
					SendHeaderCalls: []SpyServerTransportStream_SendHeaderCall{
						{OutError: errors.New("connection failed")},
					},
				},
				headerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-served-by", "test-server-0"),
			expectedError: "connection failed",
			expectedHeaderMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.s.SendHeader(tc.md)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}

			assert.Equal(t, tc.expectedHeaderMD, tc.s.headerMD)
		})
	}
}

func TestObservableServerTransportStream_SetTrailer(t *testing.T) {
	tests := []struct {
		name              string
		s                 *observableServerTransportStream
		md                metadata.MD
		expectedError     string
		expectedTrailerMD metadata.MD
	}{
		{
			name: "Success",
			s: &observableServerTransportStream{
				ServerTransportStream: &SpyServerTransportStream{
					SetTrailerCalls: []SpyServerTransportStream_SetTrailerCall{
						{OutError: nil},
					},
				},
				trailerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-request-cost", "100"),
			expectedError: "",
			expectedTrailerMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
				metadata.Pairs("x-request-cost", "100"),
			),
		},
		{
			name: "Success",
			s: &observableServerTransportStream{
				ServerTransportStream: &SpyServerTransportStream{
					SetTrailerCalls: []SpyServerTransportStream_SetTrailerCall{
						{OutError: errors.New("connection failed")},
					},
				},
				trailerMD: metadata.Pairs("existing-key", "existing-value"),
			},
			md:            metadata.Pairs("x-request-cost", "100"),
			expectedError: "connection failed",
			expectedTrailerMD: metadata.Join(
				metadata.Pairs("existing-key", "existing-value"),
			),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.s.SetTrailer(tc.md)

			if tc.expectedError == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tc.expectedError)
			}

			assert.Equal(t, tc.expectedTrailerMD, tc.s.trailerMD)
		})
	}
}

func TestObservableServerTransportStream_Header(t *testing.T) {
	tests := []struct {
		name           string
		s              *observableServerTransportStream
		expectedHeader metadata.MD
	}{
		{
			name:           "Empty",
			s:              &observableServerTransportStream{},
			expectedHeader: metadata.MD{},
		},
		{
			name: "WithHeader",
			s: &observableServerTransportStream{
				headerMD: metadata.Pairs("x-served-by", "test-server-0"),
			},
			expectedHeader: metadata.Pairs("x-served-by", "test-server-0"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedHeader, tc.s.Header())
		})
	}
}

func TestObservableServerTransportStream_Trailer(t *testing.T) {
	tests := []struct {
		name            string
		s               *observableServerTransportStream
		expectedTrailer metadata.MD
	}{
		{
			name:            "Empty",
			s:               &observableServerTransportStream{},
			expectedTrailer: metadata.MD{},
		},
		{
			name: "WithTrailer",
			s: &observableServerTransportStream{
				trailerMD: metadata.Pairs("x-request-cost", "100"),
			},
			expectedTrailer: metadata.Pairs("x-request-cost", "100"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedTrailer, tc.s.Trailer())
		})
	}
}

// -------------------------------------------------- Test Doubles --------------------------------------------------

type (
	SpyServerStream struct {
		ContextIndex int
		ContextCalls []SpyServerStream_ContextCall

		SetHeaderIndex int
		SetHeaderCalls []SpyServerStream_SetHeaderCall

		SendHeaderIndex int
		SendHeaderCalls []SpyServerStream_SendHeaderCall

		SetTrailerIndex int
		SetTrailerCalls []SpyServerStream_SetTrailerCall

		SendMsgIndex int
		SendMsgCalls []SpyServerStream_SendMsgCall

		RecvMsgIndex int
		RecvMsgCalls []SpyServerStream_RecvMsgCall
	}

	SpyServerStream_ContextCall struct {
		OutContext context.Context
	}

	SpyServerStream_SetHeaderCall struct {
		InMD     metadata.MD
		OutError error
	}

	SpyServerStream_SendHeaderCall struct {
		InMD     metadata.MD
		OutError error
	}

	SpyServerStream_SetTrailerCall struct {
		InMD metadata.MD
	}

	SpyServerStream_SendMsgCall struct {
		InMsg    any
		OutError error
	}

	SpyServerStream_RecvMsgCall struct {
		InMsg    any
		OutError error
	}
)

func (s *SpyServerStream) Context() context.Context {
	if s.ContextIndex >= len(s.ContextCalls) {
		panic("Context called more times than expected")
	}

	i := s.ContextIndex
	s.ContextIndex++

	return s.ContextCalls[i].OutContext
}

func (s *SpyServerStream) SetHeader(md metadata.MD) error {
	if s.SetHeaderIndex >= len(s.SetHeaderCalls) {
		panic("SetHeader called more times than expected")
	}

	i := s.SetHeaderIndex
	s.SetHeaderIndex++

	s.SetHeaderCalls[i].InMD = md

	return s.SetHeaderCalls[i].OutError
}

func (s *SpyServerStream) SendHeader(md metadata.MD) error {
	if s.SendHeaderIndex >= len(s.SendHeaderCalls) {
		panic("SendHeader called more times than expected")
	}

	i := s.SendHeaderIndex
	s.SendHeaderIndex++

	s.SendHeaderCalls[i].InMD = md

	return s.SendHeaderCalls[i].OutError
}

func (s *SpyServerStream) SetTrailer(md metadata.MD) {
	if s.SetTrailerIndex >= len(s.SetTrailerCalls) {
		panic("SetTrailer called more times than expected")
	}

	i := s.SetTrailerIndex
	s.SetTrailerIndex++

	s.SetTrailerCalls[i].InMD = md
}

func (s *SpyServerStream) SendMsg(msg any) error {
	if s.SendMsgIndex >= len(s.SendMsgCalls) {
		panic("SendMsg called more times than expected")
	}

	i := s.SendMsgIndex
	s.SendMsgIndex++

	s.SendMsgCalls[i].InMsg = msg

	return s.SendMsgCalls[i].OutError
}

func (s *SpyServerStream) RecvMsg(msg any) error {
	if s.RecvMsgIndex >= len(s.RecvMsgCalls) {
		panic("RecvMsg called more times than expected")
	}

	i := s.RecvMsgIndex
	s.RecvMsgIndex++

	s.RecvMsgCalls[i].InMsg = msg

	return s.RecvMsgCalls[i].OutError
}

type (
	SpyServerTransportStream struct {
		OutMethod string

		SetHeaderIndex int
		SetHeaderCalls []SpyServerTransportStream_SetHeaderCall

		SendHeaderIndex int
		SendHeaderCalls []SpyServerTransportStream_SendHeaderCall

		SetTrailerIndex int
		SetTrailerCalls []SpyServerTransportStream_SetTrailerCall
	}

	SpyServerTransportStream_SetHeaderCall struct {
		InMD     metadata.MD
		OutError error
	}

	SpyServerTransportStream_SendHeaderCall struct {
		InMD     metadata.MD
		OutError error
	}

	SpyServerTransportStream_SetTrailerCall struct {
		InMD     metadata.MD
		OutError error
	}
)

func (s *SpyServerTransportStream) Method() string {
	return s.OutMethod
}

func (s *SpyServerTransportStream) SetHeader(md metadata.MD) error {
	if s.SetHeaderIndex >= len(s.SetHeaderCalls) {
		panic("SetHeader called more times than expected")
	}

	i := s.SetHeaderIndex
	s.SetHeaderIndex++

	s.SetHeaderCalls[i].InMD = md

	return s.SetHeaderCalls[i].OutError
}

func (s *SpyServerTransportStream) SendHeader(md metadata.MD) error {
	if s.SendHeaderIndex >= len(s.SendHeaderCalls) {
		panic("SendHeader called more times than expected")
	}

	i := s.SendHeaderIndex
	s.SendHeaderIndex++

	s.SendHeaderCalls[i].InMD = md

	return s.SendHeaderCalls[i].OutError
}

func (s *SpyServerTransportStream) SetTrailer(md metadata.MD) error {
	if s.SetTrailerIndex >= len(s.SetTrailerCalls) {
		panic("SetTrailer called more times than expected")
	}

	i := s.SetTrailerIndex
	s.SetTrailerIndex++

	s.SetTrailerCalls[i].InMD = md

	return s.SetTrailerCalls[i].OutError
}
