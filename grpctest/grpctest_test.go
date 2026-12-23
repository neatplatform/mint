package grpctest

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

var (
	_ grpc.ClientStream                          = (*SpyClientStream)(nil)
	_ grpc.ServerStream                          = (*SpyServerStream)(nil)
	_ grpc.ServerTransportStream                 = (*SpyServerTransportStream)(nil)
	_ grpc.ServerStreamingClient[string]         = (*SpyServerStreamingClient[string])(nil)
	_ grpc.ServerStreamingServer[string]         = (*SpyServerStreamingServer[string])(nil)
	_ grpc.ClientStreamingClient[string, string] = (*SpyClientStreamingClient[string, string])(nil)
	_ grpc.ClientStreamingServer[string, string] = (*SpyClientStreamingServer[string, string])(nil)
	_ grpc.BidiStreamingClient[string, string]   = (*SpyBidiStreamingClient[string, string])(nil)
	_ grpc.BidiStreamingServer[string, string]   = (*SpyBidiStreamingServer[string, string])(nil)
)

func TestSpyClientStream(t *testing.T) {
	t.Run("Context", func(t *testing.T) {
		type contextKey struct{}
		ctx := context.WithValue(context.Background(), contextKey{}, "value")

		s := &SpyClientStream{
			ContextCalls: []SpyClientStream_ContextCall{
				{OutContext: ctx},
			},
		}

		assert.Equal(t, ctx, s.Context())
		assert.Equal(t, 1, s.ContextIndex)
		assert.Panics(t, func() { s.Context() })
	})

	t.Run("SendMsg", func(t *testing.T) {
		msg := "hello, world!"
		err := errors.New("error")

		s := &SpyClientStream{
			SendMsgCalls: []SpyClientStream_SendMsgCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.SendMsg(msg))
		assert.Equal(t, msg, s.SendMsgCalls[0].InMsg)
		assert.Equal(t, 1, s.SendMsgIndex)
		assert.Panics(t, func() { _ = s.SendMsg(msg) })
	})

	t.Run("RecvMsg", func(t *testing.T) {
		msg := "hello, world!"
		err := errors.New("error")

		s := &SpyClientStream{
			RecvMsgCalls: []SpyClientStream_RecvMsgCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.RecvMsg(msg))
		assert.Equal(t, msg, s.RecvMsgCalls[0].InMsg)
		assert.Equal(t, 1, s.RecvMsgIndex)
		assert.Panics(t, func() { _ = s.RecvMsg(msg) })
	})

	t.Run("Header", func(t *testing.T) {
		md := metadata.Pairs("key", "value")
		err := errors.New("error")

		s := &SpyClientStream{
			HeaderCalls: []SpyClientStream_HeaderCall{
				{OutMD: md, OutError: err},
			},
		}

		outMD, outErr := s.Header()

		assert.Equal(t, md, outMD)
		assert.Equal(t, err, outErr)
		assert.Equal(t, 1, s.HeaderIndex)
		assert.Panics(t, func() { _, _ = s.Header() })
	})

	t.Run("Trailer", func(t *testing.T) {
		md := metadata.Pairs("key", "value")

		s := &SpyClientStream{
			TrailerCalls: []SpyClientStream_TrailerCall{
				{OutMD: md},
			},
		}

		assert.Equal(t, md, s.Trailer())
		assert.Equal(t, 1, s.TrailerIndex)
		assert.Panics(t, func() { s.Trailer() })
	})

	t.Run("CloseSend", func(t *testing.T) {
		err := errors.New("error")

		s := &SpyClientStream{
			CloseSendCalls: []SpyClientStream_CloseSendCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.CloseSend())
		assert.Equal(t, 1, s.CloseSendIndex)
		assert.Panics(t, func() { _ = s.CloseSend() })
	})
}

func TestSpyServerStream(t *testing.T) {
	t.Run("Context", func(t *testing.T) {
		type contextKey struct{}
		ctx := context.WithValue(context.Background(), contextKey{}, "value")

		s := &SpyServerStream{
			ContextCalls: []SpyServerStream_ContextCall{
				{OutContext: ctx},
			},
		}

		assert.Equal(t, ctx, s.Context())
		assert.Equal(t, 1, s.ContextIndex)
		assert.Panics(t, func() { s.Context() })
	})

	t.Run("SendMsg", func(t *testing.T) {
		msg := "hello, world!"
		err := errors.New("error")

		s := &SpyServerStream{
			SendMsgCalls: []SpyServerStream_SendMsgCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.SendMsg(msg))
		assert.Equal(t, msg, s.SendMsgCalls[0].InMsg)
		assert.Equal(t, 1, s.SendMsgIndex)
		assert.Panics(t, func() { _ = s.SendMsg(msg) })
	})

	t.Run("RecvMsg", func(t *testing.T) {
		msg := "hello, world!"
		err := errors.New("error")

		s := &SpyServerStream{
			RecvMsgCalls: []SpyServerStream_RecvMsgCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.RecvMsg(msg))
		assert.Equal(t, msg, s.RecvMsgCalls[0].InMsg)
		assert.Equal(t, 1, s.RecvMsgIndex)
		assert.Panics(t, func() { _ = s.RecvMsg(msg) })
	})

	t.Run("SetHeader", func(t *testing.T) {
		md := metadata.Pairs("key", "value")
		err := errors.New("error")

		s := &SpyServerStream{
			SetHeaderCalls: []SpyServerStream_SetHeaderCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.SetHeader(md))
		assert.Equal(t, md, s.SetHeaderCalls[0].InMD)
		assert.Equal(t, 1, s.SetHeaderIndex)
		assert.Panics(t, func() { _ = s.SetHeader(md) })
	})

	t.Run("SendHeader", func(t *testing.T) {
		md := metadata.Pairs("key", "value")
		err := errors.New("error")

		s := &SpyServerStream{
			SendHeaderCalls: []SpyServerStream_SendHeaderCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.SendHeader(md))
		assert.Equal(t, md, s.SendHeaderCalls[0].InMD)
		assert.Equal(t, 1, s.SendHeaderIndex)
		assert.Panics(t, func() { _ = s.SendHeader(md) })
	})

	t.Run("SetTrailer", func(t *testing.T) {
		md := metadata.Pairs("key", "value")

		s := &SpyServerStream{
			SetTrailerCalls: []SpyServerStream_SetTrailerCall{
				{},
			},
		}

		s.SetTrailer(md)

		assert.Equal(t, md, s.SetTrailerCalls[0].InMD)
		assert.Equal(t, 1, s.SetTrailerIndex)
		assert.Panics(t, func() { s.SetTrailer(md) })
	})
}

func TestSpyServerTransportStream(t *testing.T) {
	t.Run("Method", func(t *testing.T) {
		method := "/package.Service/Method"

		s := &SpyServerTransportStream{
			OutMethod: method,
		}

		assert.Equal(t, method, s.Method())
	})

	t.Run("SetHeader", func(t *testing.T) {
		md := metadata.Pairs("key", "value")
		err := errors.New("error")

		s := &SpyServerTransportStream{
			SetHeaderCalls: []SpyServerTransportStream_SetHeaderCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.SetHeader(md))
		assert.Equal(t, md, s.SetHeaderCalls[0].InMD)
		assert.Equal(t, 1, s.SetHeaderIndex)
		assert.Panics(t, func() { _ = s.SetHeader(md) })
	})

	t.Run("SendHeader", func(t *testing.T) {
		md := metadata.Pairs("key", "value")
		err := errors.New("error")

		s := &SpyServerTransportStream{
			SendHeaderCalls: []SpyServerTransportStream_SendHeaderCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.SendHeader(md))
		assert.Equal(t, md, s.SendHeaderCalls[0].InMD)
		assert.Equal(t, 1, s.SendHeaderIndex)
		assert.Panics(t, func() { _ = s.SendHeader(md) })
	})

	t.Run("SetTrailer", func(t *testing.T) {
		md := metadata.Pairs("key", "value")
		err := errors.New("error")

		s := &SpyServerTransportStream{
			SetTrailerCalls: []SpyServerTransportStream_SetTrailerCall{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.SetTrailer(md))
		assert.Equal(t, md, s.SetTrailerCalls[0].InMD)
		assert.Equal(t, 1, s.SetTrailerIndex)
		assert.Panics(t, func() { _ = s.SetTrailer(md) })
	})
}

func TestSpyServerStreamingClient(t *testing.T) {
	t.Run("Recv", func(t *testing.T) {
		res := "hello, world!"
		err := errors.New("error")

		s := &SpyServerStreamingClient[string]{
			RecvCalls: []SpyServerStreamingClient_RecvCall[string]{
				{OutRes: &res, OutError: err},
			},
		}

		outRes, outErr := s.Recv()

		assert.Same(t, &res, outRes)
		assert.Equal(t, err, outErr)
		assert.Equal(t, 1, s.RecvIndex)
		assert.Panics(t, func() { _, _ = s.Recv() })
	})
}

func TestSpyServerStreamingServer(t *testing.T) {
	t.Run("Send", func(t *testing.T) {
		res := "hello, world!"
		err := errors.New("error")

		s := &SpyServerStreamingServer[string]{
			SendCalls: []SpyServerStreamingServer_SendCall[string]{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.Send(&res))
		assert.Same(t, &res, s.SendCalls[0].InRes)
		assert.Equal(t, 1, s.SendIndex)
		assert.Panics(t, func() { _ = s.Send(&res) })
	})
}

func TestSpyClientStreamingClient(t *testing.T) {
	t.Run("Send", func(t *testing.T) {
		req := "hello, world!"
		err := errors.New("error")

		s := &SpyClientStreamingClient[string, string]{
			SendCalls: []SpyClientStreamingClient_SendCall[string]{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.Send(&req))
		assert.Same(t, &req, s.SendCalls[0].InReq)
		assert.Equal(t, 1, s.SendIndex)
		assert.Panics(t, func() { _ = s.Send(&req) })
	})

	t.Run("CloseAndRecv", func(t *testing.T) {
		res := "hello, world!"
		err := errors.New("error")

		s := &SpyClientStreamingClient[string, string]{
			CloseAndRecvCalls: []SpyClientStreamingClient_CloseAndRecvCall[string]{
				{OutRes: &res, OutError: err},
			},
		}

		outRes, outErr := s.CloseAndRecv()

		assert.Same(t, &res, outRes)
		assert.Equal(t, err, outErr)
		assert.Equal(t, 1, s.CloseAndRecvIndex)
		assert.Panics(t, func() { _, _ = s.CloseAndRecv() })
	})
}

func TestSpyClientStreamingServer(t *testing.T) {
	t.Run("Recv", func(t *testing.T) {
		req := "hello, world!"
		err := errors.New("error")

		s := &SpyClientStreamingServer[string, string]{
			RecvCalls: []SpyClientStreamingServer_RecvCall[string]{
				{OutReq: &req, OutError: err},
			},
		}

		outReq, outErr := s.Recv()

		assert.Same(t, &req, outReq)
		assert.Equal(t, err, outErr)
		assert.Equal(t, 1, s.RecvIndex)
		assert.Panics(t, func() { _, _ = s.Recv() })
	})

	t.Run("SendAndClose", func(t *testing.T) {
		res := "hello, world!"
		err := errors.New("error")

		s := &SpyClientStreamingServer[string, string]{
			SendAndCloseCalls: []SpyClientStreamingServer_SendAndCloseCall[string]{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.SendAndClose(&res))
		assert.Same(t, &res, s.SendAndCloseCalls[0].InRes)
		assert.Equal(t, 1, s.SendAndCloseIndex)
		assert.Panics(t, func() { _ = s.SendAndClose(&res) })
	})
}

func TestSpyBidiStreamingClient(t *testing.T) {
	t.Run("Send", func(t *testing.T) {
		req := "hello, world!"
		err := errors.New("error")

		s := &SpyBidiStreamingClient[string, string]{
			SendCalls: []SpyBidiStreamingClient_SendCall[string]{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.Send(&req))
		assert.Same(t, &req, s.SendCalls[0].InReq)
		assert.Equal(t, 1, s.SendIndex)
		assert.Panics(t, func() { _ = s.Send(&req) })
	})

	t.Run("Recv", func(t *testing.T) {
		res := "hello, world!"
		err := errors.New("error")

		s := &SpyBidiStreamingClient[string, string]{
			RecvCalls: []SpyBidiStreamingClient_RecvCall[string]{
				{OutRes: &res, OutError: err},
			},
		}

		outRes, outErr := s.Recv()

		assert.Same(t, &res, outRes)
		assert.Equal(t, err, outErr)
		assert.Equal(t, 1, s.RecvIndex)
		assert.Panics(t, func() { _, _ = s.Recv() })
	})
}

func TestSpyBidiStreamingServer(t *testing.T) {
	t.Run("Recv", func(t *testing.T) {
		req := "hello, world!"
		err := errors.New("error")

		s := &SpyBidiStreamingServer[string, string]{
			RecvCalls: []SpyBidiStreamingServer_RecvCall[string]{
				{OutReq: &req, OutError: err},
			},
		}

		outReq, outErr := s.Recv()

		assert.Same(t, &req, outReq)
		assert.Equal(t, err, outErr)
		assert.Equal(t, 1, s.RecvIndex)
		assert.Panics(t, func() { _, _ = s.Recv() })
	})

	t.Run("Send", func(t *testing.T) {
		res := "hello, world!"
		err := errors.New("error")

		s := &SpyBidiStreamingServer[string, string]{
			SendCalls: []SpyBidiStreamingServer_SendCall[string]{
				{OutError: err},
			},
		}

		assert.Equal(t, err, s.Send(&res))
		assert.Same(t, &res, s.SendCalls[0].InRes)
		assert.Equal(t, 1, s.SendIndex)
		assert.Panics(t, func() { _ = s.Send(&res) })
	})
}
