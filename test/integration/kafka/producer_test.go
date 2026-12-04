//go:build integration

package kafka_test

import (
	"context"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"

	testredpanda "github.com/dz-market/platform/testkit/integration/redpanda"

	"github.com/dz-market/svc-auth/internal/infrastructure/messaging/kafka"
	"github.com/dz-market/svc-auth/internal/infrastructure/messaging/kafka/producer"
	"github.com/dz-market/svc-auth/internal/worker/outbox"
)

func TestProducer(t *testing.T) {
	broker := testredpanda.Start(t, testredpanda.Options{})

	client, err := kafka.NewProducerClient(
		kafka.ProducerOptions{
			Brokers:         []string{broker},
			ClientID:        "test-kafka-producer",
			DeliveryTimeout: 10 * time.Second,
			Log:             slog.New(slog.DiscardHandler),
		},
	)
	require.NoError(t, err)

	t.Cleanup(client.Close)

	publisher := producer.New(client)

	t.Run(
		"publish and read message", func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()

			const topic = "test-user-registered"
			createTopic(ctx, t, client, topic)

			msg := outbox.Message{
				ID:      uuid.NewV7(),
				Topic:   topic,
				Key:     "test-user",
				Payload: []byte("test-event"),
			}

			results := publisher.Publish(ctx, []outbox.Message{msg})
			require.Len(t, results, 1)
			require.NoError(t, results[0].Err)
			require.Equal(t, msg.ID, results[0].ID)

			got := readRecord(ctx, t, broker, topic)
			require.Equal(t, msg.Topic, got.Topic)
			require.Equal(t, []byte(msg.Key), got.Key)
			require.Equal(t, msg.Payload, got.Value)
			require.Contains(
				t, got.Headers, kgo.RecordHeader{
					Key:   "event-id",
					Value: []byte(msg.ID.String()),
				},
			)
		},
	)
}

func createTopic(ctx context.Context, t *testing.T, client *kgo.Client, topic string) {
	t.Helper()

	request := kmsg.NewPtrCreateTopicsRequest()
	request.Topics = []kmsg.CreateTopicsRequestTopic{
		{
			Topic:             topic,
			NumPartitions:     1,
			ReplicationFactor: 1,
		},
	}

	response, err := request.RequestWith(ctx, client)
	require.NoError(t, err)
	require.Len(t, response.Topics, 1)
	require.NoError(t, kerr.ErrorForCode(response.Topics[0].ErrorCode))
}

func readRecord(ctx context.Context, t *testing.T, broker, topic string) *kgo.Record {
	t.Helper()

	consumer, err := kgo.NewClient(
		kgo.SeedBrokers(broker),
		kgo.ConsumeTopics(topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	require.NoError(t, err)

	t.Cleanup(consumer.Close)

	fetches := consumer.PollRecords(ctx, 1)
	require.NoError(t, fetches.Err())

	records := fetches.Records()
	require.Len(t, records, 1)

	return records[0]
}
