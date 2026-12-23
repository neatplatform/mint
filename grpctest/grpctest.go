// Package grpctest provides test doubles for gRPC servers and clients.
package grpctest

import (
	"context"

	"google.golang.org/grpc/metadata"
)

type (
	// SpyClientStream is a test spy for [google.golang.org/grpc.ClientStream].
	SpyClientStream struct {
		ContextIndex int
		ContextCalls []SpyClientStream_ContextCall

		SendMsgIndex int
		SendMsgCalls []SpyClientStream_SendMsgCall

		RecvMsgIndex int
		RecvMsgCalls []SpyClientStream_RecvMsgCall

		HeaderIndex int
		HeaderCalls []SpyClientStream_HeaderCall

		TrailerIndex int
		TrailerCalls []SpyClientStream_TrailerCall

		CloseSendIndex int
		CloseSendCalls []SpyClientStream_CloseSendCall
	}

	// SpyClientStream_ContextCall scripts a single call to [SpyClientStream.Context].
	SpyClientStream_ContextCall struct {
		OutContext context.Context
	}

	// SpyClientStream_SendMsgCall describes a single call to [SpyClientStream.SendMsg].
	SpyClientStream_SendMsgCall struct {
		InMsg    any
		OutError error
	}

	// SpyClientStream_RecvMsgCall describes a single call to [SpyClientStream.RecvMsg].
	SpyClientStream_RecvMsgCall struct {
		InMsg    any
		OutError error
	}

	// SpyClientStream_HeaderCall scripts a single call to [SpyClientStream.Header].
	SpyClientStream_HeaderCall struct {
		OutMD    metadata.MD
		OutError error
	}

	// SpyClientStream_TrailerCall scripts a single call to [SpyClientStream.Trailer].
	SpyClientStream_TrailerCall struct {
		OutMD metadata.MD
	}

	// SpyClientStream_CloseSendCall scripts a single call to [SpyClientStream.CloseSend].
	SpyClientStream_CloseSendCall struct {
		OutError error
	}
)

// Context returns the OutContext of the next scripted call.
func (s *SpyClientStream) Context() context.Context {
	if s.ContextIndex >= len(s.ContextCalls) {
		panic("Context called more times than expected")
	}

	i := s.ContextIndex
	s.ContextIndex++

	return s.ContextCalls[i].OutContext
}

// SendMsg records msg and returns the OutError of the next scripted call.
func (s *SpyClientStream) SendMsg(msg any) error {
	if s.SendMsgIndex >= len(s.SendMsgCalls) {
		panic("SendMsg called more times than expected")
	}

	i := s.SendMsgIndex
	s.SendMsgIndex++

	s.SendMsgCalls[i].InMsg = msg

	return s.SendMsgCalls[i].OutError
}

// RecvMsg records msg and returns the OutError of the next scripted call.
func (s *SpyClientStream) RecvMsg(msg any) error {
	if s.RecvMsgIndex >= len(s.RecvMsgCalls) {
		panic("RecvMsg called more times than expected")
	}

	i := s.RecvMsgIndex
	s.RecvMsgIndex++

	s.RecvMsgCalls[i].InMsg = msg

	return s.RecvMsgCalls[i].OutError
}

// Header returns the OutMD and OutError of the next scripted call.
func (s *SpyClientStream) Header() (metadata.MD, error) {
	if s.HeaderIndex >= len(s.HeaderCalls) {
		panic("Header called more times than expected")
	}

	i := s.HeaderIndex
	s.HeaderIndex++

	return s.HeaderCalls[i].OutMD, s.HeaderCalls[i].OutError
}

// Trailer returns the OutMD of the next scripted call.
func (s *SpyClientStream) Trailer() metadata.MD {
	if s.TrailerIndex >= len(s.TrailerCalls) {
		panic("Trailer called more times than expected")
	}

	i := s.TrailerIndex
	s.TrailerIndex++

	return s.TrailerCalls[i].OutMD
}

// CloseSend returns the OutError of the next scripted call.
func (s *SpyClientStream) CloseSend() error {
	if s.CloseSendIndex >= len(s.CloseSendCalls) {
		panic("CloseSend called more times than expected")
	}

	i := s.CloseSendIndex
	s.CloseSendIndex++

	return s.CloseSendCalls[i].OutError
}

type (
	// SpyServerStream is a test spy for [google.golang.org/grpc.ServerStream].
	SpyServerStream struct {
		ContextIndex int
		ContextCalls []SpyServerStream_ContextCall

		SendMsgIndex int
		SendMsgCalls []SpyServerStream_SendMsgCall

		RecvMsgIndex int
		RecvMsgCalls []SpyServerStream_RecvMsgCall

		SetHeaderIndex int
		SetHeaderCalls []SpyServerStream_SetHeaderCall

		SendHeaderIndex int
		SendHeaderCalls []SpyServerStream_SendHeaderCall

		SetTrailerIndex int
		SetTrailerCalls []SpyServerStream_SetTrailerCall
	}

	// SpyServerStream_ContextCall describes a single call to [SpyServerStream.Context].
	SpyServerStream_ContextCall struct {
		OutContext context.Context
	}

	// SpyServerStream_SendMsgCall describes a single call to [SpyServerStream.SendMsg].
	SpyServerStream_SendMsgCall struct {
		InMsg    any
		OutError error
	}

	// SpyServerStream_RecvMsgCall describes a single call to [SpyServerStream.RecvMsg].
	SpyServerStream_RecvMsgCall struct {
		InMsg    any
		OutError error
	}

	// SpyServerStream_SetHeaderCall describes a single call to [SpyServerStream.SetHeader].
	SpyServerStream_SetHeaderCall struct {
		InMD     metadata.MD
		OutError error
	}

	// SpyServerStream_SendHeaderCall describes a single call to [SpyServerStream.SendHeader].
	SpyServerStream_SendHeaderCall struct {
		InMD     metadata.MD
		OutError error
	}

	// SpyServerStream_SetTrailerCall records a single call to [SpyServerStream.SetTrailer].
	SpyServerStream_SetTrailerCall struct {
		InMD metadata.MD
	}
)

// Context returns the OutContext of the next scripted call.
func (s *SpyServerStream) Context() context.Context {
	if s.ContextIndex >= len(s.ContextCalls) {
		panic("Context called more times than expected")
	}

	i := s.ContextIndex
	s.ContextIndex++

	return s.ContextCalls[i].OutContext
}

// SendMsg records msg and returns the OutError of the next scripted call.
func (s *SpyServerStream) SendMsg(msg any) error {
	if s.SendMsgIndex >= len(s.SendMsgCalls) {
		panic("SendMsg called more times than expected")
	}

	i := s.SendMsgIndex
	s.SendMsgIndex++

	s.SendMsgCalls[i].InMsg = msg

	return s.SendMsgCalls[i].OutError
}

// RecvMsg records msg and returns the OutError of the next scripted call.
func (s *SpyServerStream) RecvMsg(msg any) error {
	if s.RecvMsgIndex >= len(s.RecvMsgCalls) {
		panic("RecvMsg called more times than expected")
	}

	i := s.RecvMsgIndex
	s.RecvMsgIndex++

	s.RecvMsgCalls[i].InMsg = msg

	return s.RecvMsgCalls[i].OutError
}

// SetHeader records md and returns the OutError of the next scripted call.
func (s *SpyServerStream) SetHeader(md metadata.MD) error {
	if s.SetHeaderIndex >= len(s.SetHeaderCalls) {
		panic("SetHeader called more times than expected")
	}

	i := s.SetHeaderIndex
	s.SetHeaderIndex++

	s.SetHeaderCalls[i].InMD = md

	return s.SetHeaderCalls[i].OutError
}

// SendHeader records md and returns the OutError of the next scripted call.
func (s *SpyServerStream) SendHeader(md metadata.MD) error {
	if s.SendHeaderIndex >= len(s.SendHeaderCalls) {
		panic("SendHeader called more times than expected")
	}

	i := s.SendHeaderIndex
	s.SendHeaderIndex++

	s.SendHeaderCalls[i].InMD = md

	return s.SendHeaderCalls[i].OutError
}

// SetTrailer records md in the next scripted call.
func (s *SpyServerStream) SetTrailer(md metadata.MD) {
	if s.SetTrailerIndex >= len(s.SetTrailerCalls) {
		panic("SetTrailer called more times than expected")
	}

	i := s.SetTrailerIndex
	s.SetTrailerIndex++

	s.SetTrailerCalls[i].InMD = md
}

type (
	// SpyServerTransportStream is a test spy for [google.golang.org/grpc.ServerTransportStream].
	// It can be attached to a context with [google.golang.org/grpc.NewContextWithServerTransportStream]
	// to capture headers and trailers set via [google.golang.org/grpc.SetHeader],
	// [google.golang.org/grpc.SendHeader], and [google.golang.org/grpc.SetTrailer].
	SpyServerTransportStream struct {
		OutMethod string

		SetHeaderIndex int
		SetHeaderCalls []SpyServerTransportStream_SetHeaderCall

		SendHeaderIndex int
		SendHeaderCalls []SpyServerTransportStream_SendHeaderCall

		SetTrailerIndex int
		SetTrailerCalls []SpyServerTransportStream_SetTrailerCall
	}

	// SpyServerTransportStream_SetHeaderCall describes a single call to [SpyServerTransportStream.SetHeader].
	SpyServerTransportStream_SetHeaderCall struct {
		InMD     metadata.MD
		OutError error
	}

	// SpyServerTransportStream_SendHeaderCall describes a single call to [SpyServerTransportStream.SendHeader].
	SpyServerTransportStream_SendHeaderCall struct {
		InMD     metadata.MD
		OutError error
	}

	// SpyServerTransportStream_SetTrailerCall describes a single call to [SpyServerTransportStream.SetTrailer].
	SpyServerTransportStream_SetTrailerCall struct {
		InMD     metadata.MD
		OutError error
	}
)

// Method returns OutMethod. It can be called any number of times.
func (s *SpyServerTransportStream) Method() string {
	return s.OutMethod
}

// SetHeader records md and returns the OutError of the next scripted call.
func (s *SpyServerTransportStream) SetHeader(md metadata.MD) error {
	if s.SetHeaderIndex >= len(s.SetHeaderCalls) {
		panic("SetHeader called more times than expected")
	}

	i := s.SetHeaderIndex
	s.SetHeaderIndex++

	s.SetHeaderCalls[i].InMD = md

	return s.SetHeaderCalls[i].OutError
}

// SendHeader records md and returns the OutError of the next scripted call.
func (s *SpyServerTransportStream) SendHeader(md metadata.MD) error {
	if s.SendHeaderIndex >= len(s.SendHeaderCalls) {
		panic("SendHeader called more times than expected")
	}

	i := s.SendHeaderIndex
	s.SendHeaderIndex++

	s.SendHeaderCalls[i].InMD = md

	return s.SendHeaderCalls[i].OutError
}

// SetTrailer records md and returns the OutError of the next scripted call.
func (s *SpyServerTransportStream) SetTrailer(md metadata.MD) error {
	if s.SetTrailerIndex >= len(s.SetTrailerCalls) {
		panic("SetTrailer called more times than expected")
	}

	i := s.SetTrailerIndex
	s.SetTrailerIndex++

	s.SetTrailerCalls[i].InMD = md

	return s.SetTrailerCalls[i].OutError
}

type (
	// SpyServerStreamingClient is a test spy for [google.golang.org/grpc.ServerStreamingClient].
	// The embedded [SpyClientStream] provides the underlying stream methods.
	SpyServerStreamingClient[Res any] struct {
		SpyClientStream

		RecvIndex int
		RecvCalls []SpyServerStreamingClient_RecvCall[Res]
	}

	// SpyServerStreamingClient_RecvCall scripts a single call to [SpyServerStreamingClient.Recv].
	SpyServerStreamingClient_RecvCall[Res any] struct {
		OutRes   *Res
		OutError error
	}
)

// Recv returns the OutRes and OutError of the next scripted call.
func (s *SpyServerStreamingClient[Res]) Recv() (*Res, error) {
	if s.RecvIndex >= len(s.RecvCalls) {
		panic("Recv called more times than expected")
	}

	i := s.RecvIndex
	s.RecvIndex++

	return s.RecvCalls[i].OutRes, s.RecvCalls[i].OutError
}

type (
	// SpyServerStreamingServer is a test spy for [google.golang.org/grpc.ServerStreamingServer].
	// The embedded [SpyServerStream] provides the underlying stream methods.
	SpyServerStreamingServer[Res any] struct {
		SpyServerStream

		SendIndex int
		SendCalls []SpyServerStreamingServer_SendCall[Res]
	}

	// SpyServerStreamingServer_SendCall describes a single call to [SpyServerStreamingServer.Send].
	SpyServerStreamingServer_SendCall[Res any] struct {
		InRes    *Res
		OutError error
	}
)

// Send records res and returns the OutError of the next scripted call.
func (s *SpyServerStreamingServer[Res]) Send(res *Res) error {
	if s.SendIndex >= len(s.SendCalls) {
		panic("Send called more times than expected")
	}

	i := s.SendIndex
	s.SendIndex++

	s.SendCalls[i].InRes = res

	return s.SendCalls[i].OutError
}

type (
	// SpyClientStreamingClient is a test spy for [google.golang.org/grpc.ClientStreamingClient].
	// The embedded [SpyClientStream] provides the underlying stream methods.
	SpyClientStreamingClient[Req, Res any] struct {
		SpyClientStream

		SendIndex int
		SendCalls []SpyClientStreamingClient_SendCall[Req]

		CloseAndRecvIndex int
		CloseAndRecvCalls []SpyClientStreamingClient_CloseAndRecvCall[Res]
	}

	// SpyClientStreamingClient_SendCall describes a single call to [SpyClientStreamingClient.Send].
	SpyClientStreamingClient_SendCall[Req any] struct {
		InReq    *Req
		OutError error
	}

	// SpyClientStreamingClient_CloseAndRecvCall scripts a single call to [SpyClientStreamingClient.CloseAndRecv].
	SpyClientStreamingClient_CloseAndRecvCall[Res any] struct {
		OutRes   *Res
		OutError error
	}
)

// Send records req and returns the OutError of the next scripted call.
func (s *SpyClientStreamingClient[Req, Res]) Send(req *Req) error {
	if s.SendIndex >= len(s.SendCalls) {
		panic("Send called more times than expected")
	}

	i := s.SendIndex
	s.SendIndex++

	s.SendCalls[i].InReq = req

	return s.SendCalls[i].OutError
}

// CloseAndRecv returns the OutRes and OutError of the next scripted call.
func (s *SpyClientStreamingClient[Req, Res]) CloseAndRecv() (*Res, error) {
	if s.CloseAndRecvIndex >= len(s.CloseAndRecvCalls) {
		panic("CloseAndRecv called more times than expected")
	}

	i := s.CloseAndRecvIndex
	s.CloseAndRecvIndex++

	return s.CloseAndRecvCalls[i].OutRes, s.CloseAndRecvCalls[i].OutError
}

type (
	// SpyClientStreamingServer is a test spy for [google.golang.org/grpc.ClientStreamingServer].
	// The embedded [SpyServerStream] provides the underlying stream methods.
	SpyClientStreamingServer[Req, Res any] struct {
		SpyServerStream

		RecvIndex int
		RecvCalls []SpyClientStreamingServer_RecvCall[Req]

		SendAndCloseIndex int
		SendAndCloseCalls []SpyClientStreamingServer_SendAndCloseCall[Res]
	}

	// SpyClientStreamingServer_RecvCall scripts a single call to [SpyClientStreamingServer.Recv].
	SpyClientStreamingServer_RecvCall[Req any] struct {
		OutReq   *Req
		OutError error
	}

	// SpyClientStreamingServer_SendAndCloseCall describes a single call to [SpyClientStreamingServer.SendAndClose].
	SpyClientStreamingServer_SendAndCloseCall[Res any] struct {
		InRes    *Res
		OutError error
	}
)

// Recv returns the OutReq and OutError of the next scripted call.
func (s *SpyClientStreamingServer[Req, Res]) Recv() (*Req, error) {
	if s.RecvIndex >= len(s.RecvCalls) {
		panic("Recv called more times than expected")
	}

	i := s.RecvIndex
	s.RecvIndex++

	return s.RecvCalls[i].OutReq, s.RecvCalls[i].OutError
}

// SendAndClose records res and returns the OutError of the next scripted call.
func (s *SpyClientStreamingServer[Req, Res]) SendAndClose(res *Res) error {
	if s.SendAndCloseIndex >= len(s.SendAndCloseCalls) {
		panic("SendAndClose called more times than expected")
	}

	i := s.SendAndCloseIndex
	s.SendAndCloseIndex++

	s.SendAndCloseCalls[i].InRes = res

	return s.SendAndCloseCalls[i].OutError
}

type (
	// SpyBidiStreamingClient is a test spy for [google.golang.org/grpc.BidiStreamingClient].
	// The embedded [SpyClientStream] provides the underlying stream methods.
	SpyBidiStreamingClient[Req, Res any] struct {
		SpyClientStream

		SendIndex int
		SendCalls []SpyBidiStreamingClient_SendCall[Req]

		RecvIndex int
		RecvCalls []SpyBidiStreamingClient_RecvCall[Res]
	}

	// SpyBidiStreamingClient_SendCall describes a single call to [SpyBidiStreamingClient.Send].
	SpyBidiStreamingClient_SendCall[Req any] struct {
		InReq    *Req
		OutError error
	}

	// SpyBidiStreamingClient_RecvCall scripts a single call to [SpyBidiStreamingClient.Recv].
	SpyBidiStreamingClient_RecvCall[Res any] struct {
		OutRes   *Res
		OutError error
	}
)

// Send records req and returns the OutError of the next scripted call.
func (s *SpyBidiStreamingClient[Req, Res]) Send(req *Req) error {
	if s.SendIndex >= len(s.SendCalls) {
		panic("Send called more times than expected")
	}

	i := s.SendIndex
	s.SendIndex++

	s.SendCalls[i].InReq = req

	return s.SendCalls[i].OutError
}

// Recv returns the OutRes and OutError of the next scripted call.
func (s *SpyBidiStreamingClient[Req, Res]) Recv() (*Res, error) {
	if s.RecvIndex >= len(s.RecvCalls) {
		panic("Recv called more times than expected")
	}

	i := s.RecvIndex
	s.RecvIndex++

	return s.RecvCalls[i].OutRes, s.RecvCalls[i].OutError
}

type (
	// SpyBidiStreamingServer is a test spy for [google.golang.org/grpc.BidiStreamingServer].
	// The embedded [SpyServerStream] provides the underlying stream methods.
	SpyBidiStreamingServer[Req, Res any] struct {
		SpyServerStream

		RecvIndex int
		RecvCalls []SpyBidiStreamingServer_RecvCall[Req]

		SendIndex int
		SendCalls []SpyBidiStreamingServer_SendCall[Res]
	}

	// SpyBidiStreamingServer_RecvCall scripts a single call to [SpyBidiStreamingServer.Recv].
	SpyBidiStreamingServer_RecvCall[Req any] struct {
		OutReq   *Req
		OutError error
	}

	// SpyBidiStreamingServer_SendCall describes a single call to [SpyBidiStreamingServer.Send].
	SpyBidiStreamingServer_SendCall[Res any] struct {
		InRes    *Res
		OutError error
	}
)

// Recv returns the OutReq and OutError of the next scripted call.
func (s *SpyBidiStreamingServer[Req, Res]) Recv() (*Req, error) {
	if s.RecvIndex >= len(s.RecvCalls) {
		panic("Recv called more times than expected")
	}

	i := s.RecvIndex
	s.RecvIndex++

	return s.RecvCalls[i].OutReq, s.RecvCalls[i].OutError
}

// Send records res and returns the OutError of the next scripted call.
func (s *SpyBidiStreamingServer[Req, Res]) Send(res *Res) error {
	if s.SendIndex >= len(s.SendCalls) {
		panic("Send called more times than expected")
	}

	i := s.SendIndex
	s.SendIndex++

	s.SendCalls[i].InRes = res

	return s.SendCalls[i].OutError
}
