package gateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	authpb "github.com/DANG-PH/api-gateway-go/internal/protocol/pb/auth"
	"github.com/DANG-PH/api-gateway-go/internal/gateway/clients"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var errAuthDown = errors.New("auth service down")

// fakeAuthClient chỉ cài GetTokenVersion và GetBan; các method khác panicked
// nếu bị gọi (embedded interface nil) — đủ để kiểm tra verifySession.
type fakeAuthClient struct {
	authpb.AuthServiceClient
	version     int32
	versionErr  error
	ban         bool
	banErr      error
	versionCalls int
	banCalls     int
}

func (f *fakeAuthClient) GetTokenVersion(ctx context.Context, req *authpb.GetTokenVersionRequest, opts ...grpc.CallOption) (*authpb.GetTokenVersionResponse, error) {
	f.versionCalls++
	if f.versionErr != nil {
		return nil, f.versionErr
	}
	return &authpb.GetTokenVersionResponse{TokenVersion: f.version}, nil
}

func (f *fakeAuthClient) GetBan(ctx context.Context, req *authpb.GetBanRequest, opts ...grpc.CallOption) (*authpb.GetBanResponse, error) {
	f.banCalls++
	if f.banErr != nil {
		return nil, f.banErr
	}
	return &authpb.GetBanResponse{Success: f.ban}, nil
}

func signClaims(t *testing.T, a *Authenticator, claims Claims) string {
	t.Helper()
	token, err := a.Sign(claims)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return token
}

func newTestHandler(a *Authenticator, authClient authpb.AuthServiceClient) *Handler {
	return &Handler{
		clients:    &clients.Clients{Auth: authClient},
		authn:      a,
		redisAvail: false,
	}
}

func reqWithBearer(token string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/user/profile", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

func validClaims(tokenVersion int32) Claims {
	return Claims{UserID: 1, Username: "u", Role: "USER", TokenVersion: tokenVersion, ExpiresAt: 4102444800}
}

func TestRequireAuthRejectsStaleTokenVersion(t *testing.T) {
	a, err := NewAuthenticator("test-secret")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeAuthClient{version: 3, ban: true}
	h := newTestHandler(a, fake)
	claims, he := h.requireAuth(reqWithBearer(signClaims(t, a, validClaims(2))))
	if he == nil || he.Status != http.StatusUnauthorized {
		t.Fatalf("expected 401, got claims=%v he=%v", claims, he)
	}
	if fake.banCalls != 0 {
		t.Fatal("GetBan must not be called when tokenVersion is stale")
	}
}

func TestRequireAuthRejectsBannedUser(t *testing.T) {
	a, err := NewAuthenticator("test-secret")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeAuthClient{version: 2, ban: false}
	h := newTestHandler(a, fake)
	claims, he := h.requireAuth(reqWithBearer(signClaims(t, a, validClaims(2))))
	if he == nil || he.Status != http.StatusForbidden {
		t.Fatalf("expected 403, got claims=%v he=%v", claims, he)
	}
}

func TestRequireAuthAcceptsCurrentSession(t *testing.T) {
	a, err := NewAuthenticator("test-secret")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeAuthClient{version: 2, ban: true}
	h := newTestHandler(a, fake)
	claims, he := h.requireAuth(reqWithBearer(signClaims(t, a, validClaims(2))))
	if he != nil {
		t.Fatalf("expected nil error, got %v", he)
	}
	if claims == nil || claims.UserID != 1 {
		t.Fatalf("expected claims user 1, got %+v", claims)
	}
}

func TestRequireAuthFailClosedWhenAuthDown(t *testing.T) {
	a, err := NewAuthenticator("test-secret")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeAuthClient{versionErr: errAuthDown}
	h := newTestHandler(a, fake)
	_, he := h.requireAuth(reqWithBearer(signClaims(t, a, validClaims(2))))
	if he == nil || he.Status != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 fail-closed, got %v", he)
	}
}

func TestRequireAuthUnknownUserIsUnauthorized(t *testing.T) {
	a, err := NewAuthenticator("test-secret")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeAuthClient{versionErr: status.Error(codes.NotFound, "User not found")}
	h := newTestHandler(a, fake)
	_, he := h.requireAuth(reqWithBearer(signClaims(t, a, validClaims(2))))
	if he == nil || he.Status != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unknown user, got %v", he)
	}
}
