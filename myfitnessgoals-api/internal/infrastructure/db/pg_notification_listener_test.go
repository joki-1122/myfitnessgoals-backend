package db

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type notificationListenerTestLogger struct{}

func (l *notificationListenerTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *notificationListenerTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *notificationListenerTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *notificationListenerTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *notificationListenerTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *notificationListenerTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *notificationListenerTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *notificationListenerTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *notificationListenerTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

type fakeNotificationConnFactory struct {
	conn *fakeNotificationConn

	mu           sync.Mutex
	connectCount int
}

func (f *fakeNotificationConnFactory) Connect(_ context.Context) (pgNotificationConn, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.connectCount++
	return f.conn, nil
}

func (f *fakeNotificationConnFactory) getConnectCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.connectCount
}

type fakeNotificationConn struct {
	notifications chan *pgconn.Notification

	mu         sync.Mutex
	execs      []string
	closeCount int
}

func newFakeNotificationConn() *fakeNotificationConn {
	return &fakeNotificationConn{
		notifications: make(chan *pgconn.Notification, 8),
	}
}

func (c *fakeNotificationConn) Exec(_ context.Context, sql string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.execs = append(c.execs, sql)
	return nil
}

func (c *fakeNotificationConn) WaitForNotification(ctx context.Context) (*pgconn.Notification, error) {
	select {
	case notification := <-c.notifications:
		return notification, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *fakeNotificationConn) Close(_ context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeCount++
	return nil
}

func (c *fakeNotificationConn) getExecs() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.execs...)
}

func (c *fakeNotificationConn) getCloseCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closeCount
}

func readNotification(t *testing.T, ch <-chan gateway.Notification) gateway.Notification {
	t.Helper()

	select {
	case notification := <-ch:
		return notification
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for notification")
		return gateway.Notification{}
	}
}

func TestPgNotificationListener_FanOutsSharedChannelOverSingleConnection(t *testing.T) {
	conn := newFakeNotificationConn()
	factory := &fakeNotificationConnFactory{conn: conn}
	listener := newPgNotificationListener(factory, &notificationListenerTestLogger{})
	t.Cleanup(func() {
		require.NoError(t, listener.Close(context.Background()))
	})

	ctxOne, cancelOne := context.WithCancel(context.Background())
	defer cancelOne()
	ctxTwo, cancelTwo := context.WithCancel(context.Background())
	defer cancelTwo()

	first, err := listener.Listen(ctxOne, "new_message_user_1")
	require.NoError(t, err)

	second, err := listener.Listen(ctxTwo, "new_message_user_1")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return factory.getConnectCount() == 1 &&
			assert.ObjectsAreEqual([]string{"LISTEN new_message_user_1"}, conn.getExecs())
	}, 2*time.Second, 20*time.Millisecond)

	conn.notifications <- &pgconn.Notification{
		Channel: "new_message_user_1",
		Payload: `{"id":"message-1"}`,
	}

	firstNotification := readNotification(t, first)
	secondNotification := readNotification(t, second)

	assert.Equal(t, "new_message_user_1", firstNotification.Channel)
	assert.Equal(t, `{"id":"message-1"}`, firstNotification.Payload)
	assert.Equal(t, firstNotification, secondNotification)

	cancelOne()
	cancelTwo()

	require.Eventually(t, func() bool {
		execs := conn.getExecs()
		return len(execs) == 1 &&
			execs[0] == "LISTEN new_message_user_1" &&
			conn.getCloseCount() > 0
	}, 2*time.Second, 20*time.Millisecond)
}

func TestPgNotificationListener_RoutesDifferentChannelsIndependently(t *testing.T) {
	conn := newFakeNotificationConn()
	factory := &fakeNotificationConnFactory{conn: conn}
	listener := newPgNotificationListener(factory, &notificationListenerTestLogger{})
	t.Cleanup(func() {
		require.NoError(t, listener.Close(context.Background()))
	})

	firstCtx, firstCancel := context.WithCancel(context.Background())
	defer firstCancel()
	secondCtx, secondCancel := context.WithCancel(context.Background())
	defer secondCancel()

	first, err := listener.Listen(firstCtx, "new_message_user_1")
	require.NoError(t, err)

	second, err := listener.Listen(secondCtx, "new_message_user_2")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		execs := conn.getExecs()
		return sameStrings(execs, []string{
			"LISTEN new_message_user_1",
			"LISTEN new_message_user_2",
		})
	}, 2*time.Second, 20*time.Millisecond)

	conn.notifications <- &pgconn.Notification{
		Channel: "new_message_user_2",
		Payload: `{"id":"message-2"}`,
	}

	select {
	case <-first:
		t.Fatal("unexpected notification delivered to unrelated channel subscriber")
	case <-time.After(200 * time.Millisecond):
	}

	secondNotification := readNotification(t, second)
	assert.Equal(t, "new_message_user_2", secondNotification.Channel)
	assert.Equal(t, `{"id":"message-2"}`, secondNotification.Payload)
}

func TestPgNotificationListener_RegistersNewChannelsWithoutPollingDelay(t *testing.T) {
	conn := newFakeNotificationConn()
	factory := &fakeNotificationConnFactory{conn: conn}
	listener := newPgNotificationListener(factory, &notificationListenerTestLogger{})
	t.Cleanup(func() {
		require.NoError(t, listener.Close(context.Background()))
	})

	firstCtx, firstCancel := context.WithCancel(context.Background())
	defer firstCancel()
	_, err := listener.Listen(firstCtx, "new_message_user_1")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		execs := conn.getExecs()
		return len(execs) == 1 && execs[0] == "LISTEN new_message_user_1"
	}, 2*time.Second, 20*time.Millisecond)

	secondCtx, secondCancel := context.WithCancel(context.Background())
	defer secondCancel()
	_, err = listener.Listen(secondCtx, "new_message_user_2")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		execs := conn.getExecs()
		if len(execs) < 2 {
			return false
		}
		return sameStrings(execs[:2], []string{
			"LISTEN new_message_user_1",
			"LISTEN new_message_user_2",
		})
	}, 200*time.Millisecond, 10*time.Millisecond)
}

func TestPgNotificationListener_DropsOnlySlowSubscriber(t *testing.T) {
	conn := newFakeNotificationConn()
	factory := &fakeNotificationConnFactory{conn: conn}
	listener := newPgNotificationListener(factory, &notificationListenerTestLogger{})
	t.Cleanup(func() {
		require.NoError(t, listener.Close(context.Background()))
	})

	slowCtx, slowCancel := context.WithCancel(context.Background())
	defer slowCancel()
	slowSubscriber, err := listener.Listen(slowCtx, "new_message_user_1")
	require.NoError(t, err)

	fastCtx, fastCancel := context.WithCancel(context.Background())
	defer fastCancel()
	fastSubscriber, err := listener.Listen(fastCtx, "new_message_user_1")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return factory.getConnectCount() == 1 &&
			assert.ObjectsAreEqual([]string{"LISTEN new_message_user_1"}, conn.getExecs())
	}, 2*time.Second, 20*time.Millisecond)

	received := make(chan gateway.Notification, 32)
	go func() {
		for notification := range fastSubscriber {
			received <- notification
		}
	}()

	for i := 0; i < listenerBufferSize+2; i++ {
		conn.notifications <- &pgconn.Notification{
			Channel: "new_message_user_1",
			Payload: `{"id":"message"}`,
		}
	}

	for i := 0; i < listenerBufferSize+2; i++ {
		select {
		case <-received:
		case <-time.After(2 * time.Second):
			t.Fatal("fast subscriber stopped receiving notifications after slow subscriber backlog")
		}
	}

	require.Eventually(t, func() bool {
		for {
			select {
			case _, ok := <-slowSubscriber:
				if !ok {
					return true
				}
			default:
				return false
			}
		}
	}, 2*time.Second, 20*time.Millisecond)
}

func TestPgNotificationListener_RejectsInvalidChannels(t *testing.T) {
	listener := newPgNotificationListener(&fakeNotificationConnFactory{conn: newFakeNotificationConn()}, &notificationListenerTestLogger{})
	t.Cleanup(func() {
		require.NoError(t, listener.Close(context.Background()))
	})

	notifications, err := listener.Listen(context.Background(), "new-message-bad")

	require.Error(t, err)
	assert.Nil(t, notifications)
	assert.Contains(t, err.Error(), "invalid notification channel")
}

func TestPgNotificationListener_CloseStopsRunLoopAndConnection(t *testing.T) {
	conn := newFakeNotificationConn()
	factory := &fakeNotificationConnFactory{conn: conn}
	listener := newPgNotificationListener(factory, &notificationListenerTestLogger{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_, err := listener.Listen(ctx, "new_message_user_1")
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return factory.getConnectCount() == 1
	}, 2*time.Second, 20*time.Millisecond)

	closeCtx, closeCancel := context.WithTimeout(context.Background(), time.Second)
	defer closeCancel()
	require.NoError(t, listener.Close(closeCtx))

	require.Eventually(t, func() bool {
		return conn.getCloseCount() == 1
	}, 2*time.Second, 20*time.Millisecond)
}

func sameStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}

	counts := make(map[string]int, len(want))
	for _, value := range want {
		counts[value]++
	}

	for _, value := range got {
		if counts[value] == 0 {
			return false
		}
		counts[value]--
	}

	for _, remaining := range counts {
		if remaining != 0 {
			return false
		}
	}

	return true
}
