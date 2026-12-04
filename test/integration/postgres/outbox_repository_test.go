//go:build integration

package postgres_test

import (
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	testpostgres "github.com/dz-market/platform/testkit/integration/postgres"
	autheventsv1 "github.com/dz-market/protobuf/gen/go/auth/events/v1"

	"github.com/dz-market/svc-auth/internal/domain/user"
	"github.com/dz-market/svc-auth/internal/infrastructure/persistence/postgres"
	"github.com/dz-market/svc-auth/internal/worker/outbox"
)

func TestOutboxRepository(t *testing.T) {
	pool := testpostgres.Start(
		t, testpostgres.Options{
			MigrationsDir: os.DirFS("../../../migrations"),
		},
	)
	repo := postgres.NewOutboxRepository(pool)

	const batchSize = 10

	createdAt := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	owner := user.New(user.NewEmail("test@example.com"), "password-hash", createdAt)

	prepareEvent := func(t *testing.T) (user.Registered, time.Time) {
		t.Helper()

		_, err := pool.Exec(t.Context(), "TRUNCATE outbox")
		require.NoError(t, err)

		event := user.NewRegistered(owner)
		require.NoError(t, repo.AddUserRegistered(t.Context(), event))

		var pollAt time.Time
		require.NoError(t, pool.QueryRow(t.Context(), "SELECT now()").Scan(&pollAt))

		return event, pollAt
	}

	t.Run(
		"add and read pending event", func(t *testing.T) {
			event, pollAt := prepareEvent(t)

			msgs, err := repo.Unpublished(t.Context(), batchSize, pollAt)
			require.NoError(t, err)
			require.Len(t, msgs, 1)

			msg := msgs[0]
			require.Equal(t, event.EventID, msg.ID)
			require.Equal(t, "auth.user-registered.v1", msg.Topic)
			require.Equal(t, event.UserID.String(), msg.Key)
			require.Zero(t, msg.Attempts)

			var payload autheventsv1.UserRegistered
			require.NoError(t, proto.Unmarshal(msg.Payload, &payload))
			require.Equal(t, event.EventID.String(), payload.GetEventId())
			require.Equal(t, event.UserID.String(), payload.GetUserId())
			require.WithinDuration(t, event.RegisteredAt, payload.GetRegisteredAt().AsTime(), 0)
		},
	)

	t.Run(
		"mark event as published", func(t *testing.T) {
			event, pollAt := prepareEvent(t)
			require.NoError(t, repo.MarkPublished(t.Context(), []uuid.UUID{event.EventID}, pollAt))

			msgs, err := repo.Unpublished(t.Context(), batchSize, pollAt)
			require.NoError(t, err)
			require.Empty(t, msgs)
		},
	)

	t.Run(
		"retry failed event when due", func(t *testing.T) {
			event, pollAt := prepareEvent(t)
			retryAt := pollAt.Add(time.Minute)
			failures := []outbox.Failure{
				{
					ID:      event.EventID,
					Err:     "publish failed",
					RetryAt: retryAt,
				},
			}
			require.NoError(t, repo.MarkFailed(t.Context(), failures, pollAt))

			msgs, err := repo.Unpublished(t.Context(), batchSize, pollAt)
			require.NoError(t, err)
			require.Empty(t, msgs)

			msgs, err = repo.Unpublished(t.Context(), batchSize, retryAt)
			require.NoError(t, err)
			require.Len(t, msgs, 1)
			require.Equal(t, event.EventID, msgs[0].ID)
			require.Equal(t, 1, msgs[0].Attempts)
		},
	)

	t.Run(
		"mark event as permanently failed", func(t *testing.T) {
			event, pollAt := prepareEvent(t)
			failures := []outbox.Failure{
				{
					ID:  event.EventID,
					Err: "publish failed",
				},
			}
			require.NoError(t, repo.MarkFailed(t.Context(), failures, pollAt))

			msgs, err := repo.Unpublished(t.Context(), batchSize, pollAt.Add(time.Minute))
			require.NoError(t, err)
			require.Empty(t, msgs)
		},
	)
}
