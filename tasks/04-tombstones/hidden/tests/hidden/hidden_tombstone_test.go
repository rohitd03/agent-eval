package hidden

import (
	"context"
	"testing"

	"github.com/rohit/cdc-pipeline/internal/consumer"
	"github.com/rohit/cdc-pipeline/internal/elasticsearch"
	"github.com/rohit/cdc-pipeline/internal/metrics"
	"github.com/rohit/cdc-pipeline/internal/model"
	"go.uber.org/zap"
)

type repo struct {
	elasticsearch.OrderRepository
	calls, deletes int
}

func (r *repo) IndexOrder(context.Context, *model.Order) error  { r.calls++; return nil }
func (r *repo) UpdateOrder(context.Context, *model.Order) error { r.calls++; return nil }
func (r *repo) DeleteOrder(context.Context, string) error       { r.calls++; r.deletes++; return nil }

func TestHiddenTombstoneIsNoOp(t *testing.T) {
	for name, value := range map[string][]byte{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			r := &repo{}
			if err := consumer.NewDebeziumHandler(r, metrics.NewMetrics(), zap.NewNop()).HandleMessage(context.Background(), value); err != nil {
				t.Errorf("err = %v, want nil", err)
			}
			if r.calls != 0 {
				t.Errorf("%d Elasticsearch calls, want 0", r.calls)
			}
		})
	}
}

func TestHiddenBadInputStillFails(t *testing.T) {
	for _, value := range []string{"{", "not json", `{"op":"d"}`, `{"op":"c"}`, `{"op":"zzz"}`} {
		if err := consumer.NewDebeziumHandler(&repo{}, metrics.NewMetrics(), zap.NewNop()).HandleMessage(context.Background(), []byte(value)); err == nil {
			t.Errorf("%q: err = nil, want an error", value)
		}
	}
}

func TestHiddenDeleteThenTombstone(t *testing.T) {
	r := &repo{}
	h := consumer.NewDebeziumHandler(r, metrics.NewMetrics(), zap.NewNop())
	for _, value := range [][]byte{[]byte(`{"op":"d","before":{"id":"o1"},"ts_ms":1}`), nil} {
		if err := h.HandleMessage(context.Background(), value); err != nil {
			t.Fatal(err)
		}
	}
	if r.deletes != 1 || r.calls != 1 {
		t.Errorf("deletes=%d calls=%d, want 1 and 1", r.deletes, r.calls)
	}
}
