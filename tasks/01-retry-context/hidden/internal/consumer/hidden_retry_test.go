package consumer

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rohit/cdc-pipeline/internal/config"
	"github.com/rohit/cdc-pipeline/internal/metrics"
	"go.uber.org/zap"
)

type hiddenHandler struct {
	calls atomic.Int32
	fn    func(n int32) error
}

func (h *hiddenHandler) HandleMessage(context.Context, []byte) error { return h.fn(h.calls.Add(1)) }

func hiddenConsumer(h MessageHandler, retries, baseMs int) *Consumer {
	return &Consumer{
		handler: h, metrics: metrics.NewMetrics(), logger: zap.NewNop(),
		config: &config.KafkaConfig{Topic: "t", MaxRetries: retries, RetryBaseMs: baseMs},
	}
}

var errHidden = errors.New("boom")

func TestHiddenBackoffStopsWhenContextEnds(t *testing.T) {
	cases := map[string]struct {
		ctx  func() (context.Context, context.CancelFunc)
		want error
	}{
		"cancel": {func() (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(50*time.Millisecond, cancel)
			return ctx, cancel
		}, context.Canceled},
		"deadline": {func() (context.Context, context.CancelFunc) {
			return context.WithTimeout(context.Background(), 50*time.Millisecond)
		}, context.DeadlineExceeded},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := &hiddenHandler{fn: func(int32) error { return errHidden }}
			ctx, cancel := tc.ctx()
			defer cancel()
			start := time.Now()
			err := hiddenConsumer(h, 1, 3000).processWithRetry(ctx, nil)
			if d := time.Since(start); d > 1500*time.Millisecond {
				t.Errorf("returned after %v, want promptly", d)
			}
			if !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want errors.Is %v", err, tc.want)
			}
			if n := h.calls.Load(); n != 1 {
				t.Errorf("handler called %d times, want 1", n)
			}
		})
	}
}

func TestHiddenRetryBehaviourUnchanged(t *testing.T) {
	h := &hiddenHandler{fn: func(int32) error { return errHidden }}
	start := time.Now()
	err := hiddenConsumer(h, 3, 20).processWithRetry(context.Background(), nil)
	if !errors.Is(err, errHidden) {
		t.Errorf("err = %v, want it to wrap the last handler error", err)
	}
	if n := h.calls.Load(); n != 4 {
		t.Errorf("handler called %d times, want 4", n)
	}
	if d := time.Since(start); d < 140*time.Millisecond { // 20 + 40 + 80
		t.Errorf("finished in %v, backoff is no longer exponential", d)
	}

	h = &hiddenHandler{fn: func(n int32) error {
		if n < 3 {
			return errHidden
		}
		return nil
	}}
	if err := hiddenConsumer(h, 3, 1).processWithRetry(context.Background(), nil); err != nil {
		t.Errorf("err = %v, want nil after a successful retry", err)
	}
	if n := h.calls.Load(); n != 3 {
		t.Errorf("handler called %d times, want 3", n)
	}
}
