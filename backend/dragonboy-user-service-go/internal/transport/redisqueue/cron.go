package redisqueue

import (
	"context"
	"log/slog"
	"time"

	"github.com/DANG-PH/user-service-go/internal/user"
)

// Poller mirror 2 @Cron trong user.controller.ts:
//   - pollCreatePayOutbox + pollBuyItemOutbox: EVERY_5_SECONDS
//   - recoverStuckProcessing(+BuyItem): */30 * * * * * (mỗi 30 giây)
//
// Cả hai outbox được recover chung trong RecoverStuckProcessing.
type Poller struct {
	svc user.Service
	log *slog.Logger
}

func NewPoller(svc user.Service, log *slog.Logger) *Poller {
	return &Poller{svc: svc, log: log}
}

func (p *Poller) Run(ctx context.Context) error {
	// Chạy 1 lần ngay khi start (TS @Cron cũng chạy lần đầu sau interval;
	// chạy ngay giúp outbox tồn đọng được xử lý sớm hơn).
	p.poll(ctx)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			p.poll(ctx)
		}
	}
}

func (p *Poller) poll(ctx context.Context) {
	// pollCreatePayOutbox + pollBuyItemOutbox (EVERY_5_SECONDS).
	if err := p.svc.PollCreatePayOutbox(ctx); err != nil {
		p.log.Warn("pollCreatePayOutbox failed", "err", err)
	}
	if err := p.svc.PollBuyItemOutbox(ctx); err != nil {
		p.log.Warn("pollBuyItemOutbox failed", "err", err)
	}
	if err := p.svc.RecoverStuckProcessing(ctx); err != nil {
		p.log.Warn("recover stuck processing failed", "err", err)
	}
}
