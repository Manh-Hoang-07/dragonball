package errs

import (
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestTranslateRPCError(t *testing.T) {
	st, ok := status.FromError(Translate(NotFound("Không tìm thấy account")))
	if !ok || st.Code() != codes.NotFound || st.Message() != "Không tìm thấy account" {
		t.Fatalf("unexpected: %+v", st)
	}
}

func TestTranslateDownstreamKeepsCode(t *testing.T) {
	down := status.Error(codes.FailedPrecondition, "insufficient")
	st, _ := status.FromError(Translate(down))
	if st.Code() != codes.FailedPrecondition || st.Message() != "insufficient" {
		t.Fatalf("unexpected: %+v", st)
	}
}

func TestTranslateGenericIsInternal(t *testing.T) {
	st, _ := status.FromError(Translate(errors.New("boom")))
	if st.Code() != codes.Internal {
		t.Fatalf("expected Internal, got %v", st.Code())
	}
}

func TestIsBusinessError(t *testing.T) {
	if !IsBusinessError(status.Error(codes.NotFound, "x")) {
		t.Fatal("NotFound should be business error")
	}
	if !IsBusinessError(status.Error(codes.FailedPrecondition, "x")) {
		t.Fatal("FailedPrecondition should be business error")
	}
	if IsBusinessError(status.Error(codes.Unavailable, "x")) {
		t.Fatal("Unavailable must not be business error")
	}
	if IsBusinessError(errors.New("plain")) {
		t.Fatal("plain error must not be business error")
	}
}
