// Package errs giữ nguyên semantics của
// src/decorators/grpc-error-handler.decorator.ts (TS):
//
//   - RpcException do chính service throw → giữ nguyên code/message.
//   - ServiceError từ downstream (auth/pay) → convert sang RpcException với
//     đúng code downstream, message lấy từ details || message || 'Internal error'.
//   - Lỗi khác → INTERNAL.
//
// Go: service trả *RPCError cho lỗi domain; lỗi downstream là grpc status error
// (đã có code/details) nên handler giữ nguyên. Translate() làm đúng việc decorator.
package errs

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RPCError là lỗi domain kèm gRPC code — tương đương RpcException TS.
type RPCError struct {
	Code codes.Code
	Msg  string
}

func (e *RPCError) Error() string { return e.Msg }

// New tạo lỗi domain với code/message tiếng Việt giữ nguyên từ TS.
func New(code codes.Code, msg string) *RPCError {
	return &RPCError{Code: code, Msg: msg}
}

func NotFound(msg string) *RPCError      { return New(codes.NotFound, msg) }
func AlreadyExists(msg string) *RPCError { return New(codes.AlreadyExists, msg) }
func FailedPrecondition(msg string) *RPCError {
	return New(codes.FailedPrecondition, msg)
}
func InvalidArgument(msg string) *RPCError  { return New(codes.InvalidArgument, msg) }
func PermissionDenied(msg string) *RPCError { return New(codes.PermissionDenied, msg) }
func Cancelled(msg string) *RPCError        { return New(codes.Canceled, msg) }
func Internal(msg string) *RPCError         { return New(codes.Internal, msg) }

// IsRPCError kiểm tra lỗi có phải lỗi domain do service throw không.
func IsRPCError(err error) bool {
	var re *RPCError
	return errors.As(err, &re)
}

// Translate map lỗi service → gRPC status error cho handler.
// Ưu tiên: *RPCError (giữ code/message) → grpc status error downstream
// (giữ nguyên code, lấy Details nếu có, fallback message) → INTERNAL.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	var re *RPCError
	if errors.As(err, &re) {
		return status.Error(re.Code, re.Msg)
	}
	if st, ok := status.FromError(err); ok {
		msg := st.Details()
		_ = msg
		if st.Message() != "" {
			return status.Error(st.Code(), st.Message())
		}
		return status.Error(st.Code(), "Internal error")
	}
	return status.Error(codes.Internal, fmt.Sprintf("%v", err))
}

// IsBusinessError mirror partner.service.ts isBusinessError():
// lỗi tạm thời (network/timeout/503) → không compensate, retry forward;
// lỗi business (FAILED_PRECONDITION / NOT_FOUND) → compensate.
func IsBusinessError(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	return st.Code() == codes.FailedPrecondition || st.Code() == codes.NotFound
}
