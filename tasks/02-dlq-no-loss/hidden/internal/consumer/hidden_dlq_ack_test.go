package consumer

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/rohit/cdc-pipeline/internal/config"
	"github.com/rohit/cdc-pipeline/internal/metrics"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/protocol"
	"github.com/segmentio/kafka-go/protocol/apiversions"
	"github.com/segmentio/kafka-go/protocol/metadata"
	"github.com/segmentio/kafka-go/protocol/produce"
	"go.uber.org/zap"
)

const hiddenDLQTopic = "t.dlq"

// hiddenBroker is a tiny fake Kafka broker, so no Docker is needed. It answers
// every write to the DLQ with the given error code (0 means stored). Like a real
// broker, it sends no answer when the client did not ask for one (acks=0).
func hiddenBroker(t *testing.T, code int16) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	host, p, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(p)

	serve := func(conn net.Conn) {
		defer conn.Close()
		for {
			version, id, _, req, err := protocol.ReadRequest(conn)
			if err != nil {
				return
			}
			var res protocol.Message
			switch r := req.(type) {
			case *apiversions.Request:
				res = &apiversions.Response{ApiKeys: []apiversions.ApiKeyResponse{
					{ApiKey: int16(protocol.Produce), MaxVersion: 7},
					{ApiKey: int16(protocol.Metadata), MaxVersion: 6},
					{ApiKey: int16(protocol.ApiVersions), MaxVersion: 2},
				}}
			case *metadata.Request:
				res = &metadata.Response{
					Brokers:      []metadata.ResponseBroker{{NodeID: 1, Host: host, Port: int32(port)}},
					ControllerID: 1,
					Topics: []metadata.ResponseTopic{{Name: hiddenDLQTopic, Partitions: []metadata.ResponsePartition{
						{LeaderID: 1, ReplicaNodes: []int32{1}, IsrNodes: []int32{1}},
					}}},
				}
			case *produce.Request:
				if r.Acks == 0 {
					continue
				}
				res = &produce.Response{Topics: []produce.ResponseTopic{{
					Topic: hiddenDLQTopic, Partitions: []produce.ResponsePartition{{ErrorCode: code}},
				}}}
			default: // the consumer group requests of the reader are not needed here
				return
			}
			if err := protocol.WriteResponse(conn, version, id, res); err != nil {
				return
			}
		}
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go serve(conn)
		}
	}()
	return ln.Addr().String()
}

// hiddenDLQWrite writes one message with the DLQ writer that NewConsumer builds.
func hiddenDLQWrite(t *testing.T, code int16) error {
	t.Helper()
	c := NewConsumer(&config.KafkaConfig{
		Brokers: []string{hiddenBroker(t, code)}, GroupID: "g", Topic: "t", DLQTopic: hiddenDLQTopic, MaxRetries: 1, RetryBaseMs: 1,
	}, hiddenFunc(func(context.Context, []byte) error { return nil }), metrics.NewMetrics(), zap.NewNop())
	t.Cleanup(func() { c.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return c.writer.WriteMessages(ctx, kafka.Message{Value: []byte("bad")})
}

// Offsets are committed once the DLQ write succeeds, so a write that Kafka
// rejects must come back as an error. By default kafka-go does not wait for the
// answer and reports success.
func TestHiddenDLQRejectedWriteIsAnError(t *testing.T) {
	if hiddenDLQWrite(t, int16(kafka.MessageSizeTooLarge)) == nil {
		t.Error("Kafka rejected the DLQ write but the writer reported success, so the message would be lost")
	}
}

func TestHiddenDLQAcceptedWriteSucceeds(t *testing.T) {
	if err := hiddenDLQWrite(t, 0); err != nil {
		t.Errorf("Kafka stored the message but the writer returned %v", err)
	}
}
