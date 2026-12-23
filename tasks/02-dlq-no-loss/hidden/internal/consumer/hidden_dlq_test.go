package consumer

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/rohit/cdc-pipeline/internal/config"
	appErrors "github.com/rohit/cdc-pipeline/internal/errors"
	"github.com/rohit/cdc-pipeline/internal/metrics"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type hiddenReader struct {
	mu        sync.Mutex
	queue     []kafka.Message
	committed []int64
	drained   func() // called once, when the queue is empty
}

func (r *hiddenReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	r.mu.Lock()
	if len(r.queue) > 0 {
		m := r.queue[0]
		r.queue = r.queue[1:]
		r.mu.Unlock()
		return m, nil
	}
	done := r.drained
	r.drained = nil
	r.mu.Unlock()
	if done != nil {
		done()
	}
	<-ctx.Done()
	return kafka.Message{}, ctx.Err()
}

func (r *hiddenReader) CommitMessages(_ context.Context, msgs ...kafka.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, m := range msgs {
		r.committed = append(r.committed, m.Offset)
	}
	return nil
}
func (r *hiddenReader) Close() error             { return nil }
func (r *hiddenReader) Stats() kafka.ReaderStats { return kafka.ReaderStats{} }

type hiddenWriter struct {
	mu      sync.Mutex
	err     error
	written int
}

func (w *hiddenWriter) WriteMessages(_ context.Context, msgs ...kafka.Message) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.err != nil {
		return w.err
	}
	w.written += len(msgs)
	return nil
}
func (w *hiddenWriter) Close() error { return nil }

type hiddenFunc func(ctx context.Context, b []byte) error

func (f hiddenFunc) HandleMessage(ctx context.Context, b []byte) error { return f(ctx, b) }

type hiddenNoBroker struct{}

func (hiddenNoBroker) Metadata(context.Context, *kafka.MetadataRequest) (*kafka.MetadataResponse, error) {
	return nil, errors.New("no broker")
}
func (hiddenNoBroker) ListOffsets(context.Context, *kafka.ListOffsetsRequest) (*kafka.ListOffsetsResponse, error) {
	return nil, errors.New("no broker")
}
func (hiddenNoBroker) OffsetFetch(context.Context, *kafka.OffsetFetchRequest) (*kafka.OffsetFetchResponse, error) {
	return nil, errors.New("no broker")
}

func hiddenStart(t *testing.T, ctx context.Context, r *hiddenReader, w *hiddenWriter, h MessageHandler) error {
	t.Helper()
	m := metrics.NewMetrics()
	c := &Consumer{
		reader: r, writer: w, handler: h, metrics: m, logger: zap.NewNop(),
		config:     &config.KafkaConfig{Topic: "t", GroupID: "g", DLQTopic: "t.dlq", MaxRetries: 1, RetryBaseMs: 1},
		lagMonitor: &lagMonitor{client: hiddenNoBroker{}, topic: "t", groupID: "g", metrics: m, logger: zap.NewNop()},
	}
	done := make(chan error, 1)
	go func() { done <- c.Start(ctx) }()
	select {
	case err := <-done:
		return err
	case <-time.After(15 * time.Second):
		t.Fatal("Start did not return")
		return nil
	}
}

func hiddenQueue() []kafka.Message {
	return []kafka.Message{
		{Topic: "t", Offset: 1, Value: []byte("bad")},
		{Topic: "t", Offset: 2, Value: []byte("good")},
	}
}

func TestHiddenDLQFailureStopsWithoutCommit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r := &hiddenReader{queue: hiddenQueue(), drained: cancel}
	var goodSeen bool
	err := hiddenStart(t, ctx, r, &hiddenWriter{err: errors.New("dlq down")}, hiddenFunc(func(_ context.Context, b []byte) error {
		if string(b) == "good" {
			goodSeen = true
			return nil
		}
		return errors.New("cannot process")
	}))
	if !errors.Is(err, appErrors.ErrDLQWriteFailed) {
		t.Errorf("Start returned %v, want ErrDLQWriteFailed", err)
	}
	if len(r.committed) != 0 {
		t.Errorf("committed %v, want nothing", r.committed)
	}
	if goodSeen {
		t.Error("a later message was processed after the DLQ write failed")
	}
}

func TestHiddenDLQSuccessCommitsAndContinues(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r, w := &hiddenReader{queue: hiddenQueue(), drained: cancel}, &hiddenWriter{}
	err := hiddenStart(t, ctx, r, w, hiddenFunc(func(_ context.Context, b []byte) error {
		if string(b) == "good" {
			return nil
		}
		return errors.New("cannot process")
	}))
	if err != nil {
		t.Errorf("Start returned %v, want nil on shutdown", err)
	}
	if !reflect.DeepEqual(r.committed, []int64{1, 2}) {
		t.Errorf("committed %v, want [1 2]", r.committed)
	}
	if w.written != 1 {
		t.Errorf("%d DLQ writes, want 1", w.written)
	}
}

func TestHiddenShutdownMidMessage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r, w := &hiddenReader{queue: hiddenQueue()}, &hiddenWriter{}
	err := hiddenStart(t, ctx, r, w, hiddenFunc(func(ctx context.Context, _ []byte) error {
		cancel()
		return errors.Join(errors.New("es request aborted"), context.Canceled)
	}))
	if err != nil {
		t.Errorf("Start returned %v, want nil on shutdown", err)
	}
	if len(r.committed) != 0 || w.written != 0 {
		t.Errorf("committed %v with %d DLQ writes, want neither", r.committed, w.written)
	}
}
