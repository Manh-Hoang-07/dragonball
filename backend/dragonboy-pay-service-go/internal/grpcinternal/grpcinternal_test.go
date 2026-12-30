package grpcinternal

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func handler(ctx context.Context, req any) (any, error) { return "ok", nil }

func TestServerInterceptorRequiresToken(t *testing.T) {
	interceptor := UnaryServerInterceptor("secret")

	if _, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{}, handler); err == nil {
		t.Fatal("expected rejection without metadata")
	} else if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated, got %v", err)
	}

	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataKey, "wrong"))
	if _, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{}, handler); err == nil {
		t.Fatal("expected rejection with wrong token")
	}

	ctx = metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataKey, "secret"))
	got, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{}, handler)
	if err != nil {
		t.Fatalf("expected acceptance with correct token, got %v", err)
	}
	if got != "ok" {
		t.Fatalf("expected handler result, got %v", got)
	}
}

func TestClientInterceptorAttachesToken(t *testing.T) {
	invoker := func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok || len(md.Get(MetadataKey)) != 1 || md.Get(MetadataKey)[0] != "secret" {
			t.Errorf("expected outgoing metadata %q, got ok=%v md=%v", MetadataKey, ok, md)
		}
		return nil
	}
	if err := UnaryClientInterceptor("secret")(context.Background(), "/svc/Method", nil, nil, nil, invoker); err != nil {
		t.Fatal(err)
	}
	// Token rỗng thì không đính kèm (server sẽ từ chối).
	empty := UnaryClientInterceptor("")
	_ = empty(context.Background(), "/svc/Method", nil, nil, nil, func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		if md, ok := metadata.FromOutgoingContext(ctx); ok && len(md.Get(MetadataKey)) != 0 {
			t.Errorf("empty token must not attach metadata, got %v", md)
		}
		return nil
	})
}
