package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/DANG-PH/queue-service-go/internal/email"
	pb "github.com/DANG-PH/queue-service-go/internal/protocol/pb"
)

type fakeEmail struct {
	calls int
	err   error // tra loi err cho lan goi dau tien
}

func (f *fakeEmail) SendMail(email.Message) error {
	f.calls++
	if f.err != nil && f.calls == 1 {
		return f.err
	}
	return nil
}

type fakeItem struct {
	addCalls  int
	swapCalls int
	addErr    error
	swapErr   error
}

func (f *fakeItem) HandleAddItem(_ context.Context, _ *pb.AddItemRequest) (*pb.ItemResponse, error) {
	f.addCalls++
	if f.addErr != nil {
		return nil, f.addErr
	}
	return &pb.ItemResponse{}, nil
}

func (f *fakeItem) HandleSwapItem(_ context.Context, _ *pb.SwapItemRequest) (*pb.SwapItemResponse, error) {
	f.swapCalls++
	if f.swapErr != nil {
		return nil, f.swapErr
	}
	return &pb.SwapItemResponse{}, nil
}

type fakePublisher struct {
	published []redis.XAddArgs
	err       error
}

func (f *fakePublisher) XAdd(ctx context.Context, args *redis.XAddArgs) *redis.StringCmd {
	f.published = append(f.published, *args)
	cmd := redis.NewStringCmd(ctx)
	if f.err != nil {
		cmd.SetErr(f.err)
	}
	return cmd
}

func newTestHandler(fe *fakeEmail, fi *fakeItem, pub *fakePublisher) *Handler {
	h := NewHandler(fe, fi, "email_queue", slog.New(slog.NewTextHandler(discard{}, nil)))
	if pub != nil {
		h.SetPublisher(pub)
	}
	return h
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

func TestSendEmailRetriesOnce(t *testing.T) {
	fe := &fakeEmail{err: errors.New("smtp down")}
	h := newTestHandler(fe, &fakeItem{}, nil)
	body, _ := json.Marshal(sendEmailPayload{To: "a@b.c", Subject: "s", HTML: "<p>hi</p>"})
	start := time.Now()
	if err := h.Handle(context.Background(), PatternSendEmail, body); err != nil {
		t.Fatalf("handleSendEmail should not return error after retries: %v", err)
	}
	if fe.calls != 2 {
		t.Fatalf("want 2 attempts, got %d", fe.calls)
	}
	// TS: sleep 5s giua hai lan. Khong can assert tung giay, chi can chac
	// retry khong phat ngay lap tuc.
	if time.Since(start) < 4*time.Second {
		t.Fatalf("retry happened too fast: %v", time.Since(start))
	}
}

func TestSaveItemRetriesThreeTimesThenErrors(t *testing.T) {
	fi := &fakeItem{addErr: errors.New("grpc down")}
	h := newTestHandler(&fakeEmail{}, fi, nil)
	body, _ := json.Marshal(SaveItemPayload{Data: &pb.Item{UserId: 42, Uuid: "u1"}})
	if err := h.Handle(context.Background(), PatternSaveItem, body); err == nil {
		t.Fatal("want error after 3 attempts")
	}
	if fi.addCalls != 3 {
		t.Fatalf("want 3 attempts, got %d", fi.addCalls)
	}
}

func TestSwapSkipsEmptyOffers(t *testing.T) {
	fi := &fakeItem{}
	h := newTestHandler(&fakeEmail{}, fi, nil)
	body, _ := json.Marshal(swapPayload{Offers: []swapOffer{
		{ItemUUIDs: nil, SwapUserID: 1},
		{ItemUUIDs: []string{"x"}, SwapUserID: 2},
	}})
	if err := h.Handle(context.Background(), PatternSwap, body); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fi.swapCalls != 1 {
		t.Fatalf("want 1 swap call, got %d", fi.swapCalls)
	}
}

func TestSendEmailsPublishesOnePerRecipient(t *testing.T) {
	pub := &fakePublisher{}
	h := newTestHandler(&fakeEmail{}, &fakeItem{}, pub)
	body, _ := json.Marshal(sendEmailsPayload{Emails: []string{"a@b.c", "c@d.e"}, Subject: "s", HTML: "<p>hi</p>"})
	if err := h.Handle(context.Background(), PatternSendEmails, body); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pub.published) != 2 {
		t.Fatalf("want 2 published, got %d", len(pub.published))
	}
	for _, m := range pub.published {
		if m.Stream != "email_queue" {
			t.Fatalf("want stream %q, got %q", "email_queue", m.Stream)
		}
		vals, _ := m.Values.(map[string]any)
		if pattern, _ := vals["pattern"].(string); pattern != PatternSendEmail {
			t.Fatalf("want pattern %q, got %q", PatternSendEmail, pattern)
		}
	}
	vals, _ := pub.published[0].Values.(map[string]any)
	var first sendEmailPayload
	if err := json.Unmarshal([]byte(vals["body"].(string)), &first); err != nil || first.To != "a@b.c" {
		t.Fatalf("first published payload wrong: %+v err=%v", first, err)
	}
}

func TestUnknownPatternDropped(t *testing.T) {
	h := newTestHandler(&fakeEmail{}, &fakeItem{}, nil)
	if err := h.Handle(context.Background(), "nope", []byte("{}")); err != nil {
		t.Fatalf("unknown pattern should be dropped without error: %v", err)
	}
}

func TestInvalidJSONReturnsError(t *testing.T) {
	h := newTestHandler(&fakeEmail{}, &fakeItem{}, nil)
	if err := h.Handle(context.Background(), PatternSaveItem, []byte("{bad")); err == nil {
		t.Fatal("want decode error")
	}
}
