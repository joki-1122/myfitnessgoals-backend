package db

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

const (
	listenerConnectTimeout = 5 * time.Second
	listenerCommandTimeout = 2 * time.Second
	listenerBufferSize     = 16
)

var validNotificationChannel = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var _ gateway.NotificationListener = (*PgNotificationListener)(nil)

type pgNotificationConn interface {
	Exec(ctx context.Context, sql string) error
	WaitForNotification(ctx context.Context) (*pgconn.Notification, error)
	Close(ctx context.Context) error
}

type pgNotificationConnFactory interface {
	Connect(ctx context.Context) (pgNotificationConn, error)
}

type pgxNotificationConnFactory struct {
	dsn string
}

func (f *pgxNotificationConnFactory) Connect(ctx context.Context) (pgNotificationConn, error) {
	conn, err := pgx.Connect(ctx, f.dsn)
	if err != nil {
		return nil, err
	}
	return &pgxNotificationConn{conn: conn}, nil
}

type pgxNotificationConn struct {
	conn *pgx.Conn
}

func (c *pgxNotificationConn) Exec(ctx context.Context, sql string) error {
	_, err := c.conn.Exec(ctx, sql)
	return err
}

func (c *pgxNotificationConn) WaitForNotification(ctx context.Context) (*pgconn.Notification, error) {
	return c.conn.WaitForNotification(ctx)
}

func (c *pgxNotificationConn) Close(ctx context.Context) error {
	return c.conn.Close(ctx)
}

type notificationSubscriber struct {
	id uint64
	ch chan gateway.Notification

	mu     sync.Mutex
	closed bool
}

func (s *notificationSubscriber) trySend(notification gateway.Notification) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return false
	}

	select {
	case s.ch <- notification:
		return true
	default:
		return false
	}
}

func (s *notificationSubscriber) close() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return false
	}

	s.closed = true
	close(s.ch)
	return true
}

type listenerState struct {
	conn             pgNotificationConn
	listenedChannels map[string]struct{}
}

type PgNotificationListener struct {
	factory pgNotificationConnFactory
	logger  logging.UnifiedLogger

	mu          sync.RWMutex
	subscribers map[string]map[uint64]*notificationSubscriber
	wakeCh      chan struct{}
	stopCh      chan struct{}
	doneCh      chan struct{}
	closeOnce   sync.Once
	nextID      atomic.Uint64
}

func NewPgNotificationListener(dsn string, logger logging.UnifiedLogger) *PgNotificationListener {
	return newPgNotificationListener(&pgxNotificationConnFactory{dsn: dsn}, logger)
}

func newPgNotificationListener(factory pgNotificationConnFactory, logger logging.UnifiedLogger) *PgNotificationListener {
	listener := &PgNotificationListener{
		factory:     factory,
		logger:      logger,
		subscribers: make(map[string]map[uint64]*notificationSubscriber),
		wakeCh:      make(chan struct{}, 1),
		stopCh:      make(chan struct{}),
		doneCh:      make(chan struct{}),
	}
	go listener.run()
	return listener
}

func (p *PgNotificationListener) Listen(ctx context.Context, channel string) (<-chan gateway.Notification, error) {
	if !validNotificationChannel.MatchString(channel) {
		return nil, fmt.Errorf("invalid notification channel %q", channel)
	}
	if p.isStopping() {
		return nil, fmt.Errorf("notification listener is shutting down")
	}

	subscriber := &notificationSubscriber{
		id: p.nextID.Add(1),
		ch: make(chan gateway.Notification, listenerBufferSize),
	}

	shouldWake := false
	p.mu.Lock()
	channelSubscribers, exists := p.subscribers[channel]
	if !exists {
		channelSubscribers = make(map[uint64]*notificationSubscriber)
		p.subscribers[channel] = channelSubscribers
		shouldWake = true
	}
	channelSubscribers[subscriber.id] = subscriber
	p.mu.Unlock()

	if shouldWake {
		p.signalWake()
	}

	go func() {
		<-ctx.Done()
		p.removeSubscriber(channel, subscriber.id, "subscription context canceled")
	}()

	return subscriber.ch, nil
}

func (p *PgNotificationListener) run() {
	defer close(p.doneCh)

	state := listenerState{
		listenedChannels: make(map[string]struct{}),
	}

	const (
		initialBackoff = 100 * time.Millisecond
		maxBackoff     = 5 * time.Second
	)
	backoff := initialBackoff

	for {
		if p.isStopping() {
			p.closeConnection(context.Background(), &state)
			return
		}

		desiredChannels, subscriberCount := p.snapshotChannels()
		if subscriberCount == 0 {
			p.closeConnection(context.Background(), &state)
			state.listenedChannels = make(map[string]struct{})
			if !p.waitForWake() {
				return
			}
			backoff = initialBackoff
			continue
		}

		if state.conn == nil {
			if err := p.connect(context.Background(), &state); err != nil {
				p.logger.WarnContext(context.Background(), "Failed to connect notification listener, will retry",
					zap.Error(err),
					zap.Duration("backoff", backoff),
				)
				if !p.sleepWithJitter(backoff) {
					return
				}
				backoff = min(backoff*2, maxBackoff)
				continue
			}
			backoff = initialBackoff
		}

		if err := p.syncChannels(context.Background(), state.conn, state.listenedChannels, desiredChannels); err != nil {
			p.logger.WarnContext(context.Background(), "Failed to synchronize LISTEN channels, reconnecting",
				zap.Error(err),
			)
			p.closeConnection(context.Background(), &state)
			state.listenedChannels = make(map[string]struct{})
			continue
		}

		notification, interrupted, stopped, err := p.waitForNotificationOrWake(state.conn)
		if stopped {
			p.closeConnection(context.Background(), &state)
			return
		}
		if interrupted {
			continue
		}
		if err != nil {
			p.logger.WarnContext(context.Background(), "Notification listener error, reconnecting",
				zap.Error(err),
			)
			p.closeConnection(context.Background(), &state)
			state.listenedChannels = make(map[string]struct{})
			continue
		}

		p.dispatch(notification)
	}
}

func (p *PgNotificationListener) connect(ctx context.Context, state *listenerState) error {
	connectCtx, cancel := context.WithTimeout(ctx, listenerConnectTimeout)
	defer cancel()

	conn, err := p.factory.Connect(connectCtx)
	if err != nil {
		return err
	}

	state.conn = conn
	p.logger.InfoContext(ctx, "Postgres notification listener connected")
	return nil
}

func (p *PgNotificationListener) syncChannels(
	ctx context.Context,
	conn pgNotificationConn,
	listenedChannels map[string]struct{},
	desiredChannels map[string]struct{},
) error {
	for channel := range listenedChannels {
		if _, stillNeeded := desiredChannels[channel]; stillNeeded {
			continue
		}
		if err := p.unlistenFromChannel(ctx, conn, channel); err != nil {
			return err
		}
		delete(listenedChannels, channel)
	}

	for channel := range desiredChannels {
		if _, alreadyListening := listenedChannels[channel]; alreadyListening {
			continue
		}
		if err := p.listenOnChannel(ctx, conn, channel); err != nil {
			return err
		}
		listenedChannels[channel] = struct{}{}
	}

	return nil
}

func (p *PgNotificationListener) waitForNotificationOrWake(conn pgNotificationConn) (notification *pgconn.Notification, interrupted, stopped bool, err error) {
	waitCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wakeDone := make(chan struct{})
	go func() {
		select {
		case <-p.wakeCh:
			cancel()
		case <-p.stopCh:
			cancel()
		case <-waitCtx.Done():
		}
		close(wakeDone)
	}()

	notification, err = conn.WaitForNotification(waitCtx)
	cancel()
	<-wakeDone

	if err != nil {
		if errors.Is(err, context.Canceled) {
			if p.isStopping() {
				return nil, false, true, nil
			}
			p.drainWakeSignals()
			return nil, true, false, nil
		}
		return nil, false, false, err
	}

	return notification, false, false, nil
}

func (p *PgNotificationListener) Close(ctx context.Context) error {
	p.closeOnce.Do(func() {
		close(p.stopCh)
		p.signalWake()
	})

	select {
	case <-p.doneCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *PgNotificationListener) dispatch(notification *pgconn.Notification) {
	subscribers := p.snapshotSubscribers(notification.Channel)
	if len(subscribers) == 0 {
		return
	}

	payload := gateway.Notification{
		Channel: notification.Channel,
		Payload: notification.Payload,
	}

	slowSubscribers := make([]uint64, 0)
	for _, subscriber := range subscribers {
		if subscriber.trySend(payload) {
			continue
		}
		slowSubscribers = append(slowSubscribers, subscriber.id)
	}

	for _, subscriberID := range slowSubscribers {
		p.logger.WarnContext(context.Background(), "Disconnecting slow SSE notification subscriber",
			zap.String("channel", notification.Channel),
			zap.Uint64("subscriber_id", subscriberID),
		)
		p.removeSubscriber(notification.Channel, subscriberID, "notification queue full")
	}
}

func (p *PgNotificationListener) removeSubscriber(channel string, subscriberID uint64, reason string) {
	var (
		subscriber *notificationSubscriber
		shouldWake bool
	)

	p.mu.Lock()
	channelSubscribers, exists := p.subscribers[channel]
	if exists {
		subscriber = channelSubscribers[subscriberID]
		delete(channelSubscribers, subscriberID)
		if len(channelSubscribers) == 0 {
			delete(p.subscribers, channel)
			shouldWake = true
		}
	}
	p.mu.Unlock()

	if subscriber == nil {
		return
	}

	if subscriber.close() {
		p.logger.DebugContext(context.Background(), "Removed Postgres notification subscriber",
			zap.String("channel", channel),
			zap.Uint64("subscriber_id", subscriberID),
			zap.String("reason", reason),
		)
	}

	if shouldWake {
		p.signalWake()
	}
}

func (p *PgNotificationListener) snapshotChannels() (channels map[string]struct{}, subscriberCount int) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	channels = make(map[string]struct{}, len(p.subscribers))
	subscriberCount = 0
	for channel, subscribers := range p.subscribers {
		if len(subscribers) == 0 {
			continue
		}
		channels[channel] = struct{}{}
		subscriberCount += len(subscribers)
	}

	return channels, subscriberCount
}

func (p *PgNotificationListener) snapshotSubscribers(channel string) []*notificationSubscriber {
	p.mu.RLock()
	defer p.mu.RUnlock()

	channelSubscribers, exists := p.subscribers[channel]
	if !exists {
		return nil
	}

	subscribers := make([]*notificationSubscriber, 0, len(channelSubscribers))
	for _, subscriber := range channelSubscribers {
		subscribers = append(subscribers, subscriber)
	}

	return subscribers
}

func (p *PgNotificationListener) listenOnChannel(ctx context.Context, conn pgNotificationConn, channel string) error {
	commandCtx, cancel := context.WithTimeout(ctx, listenerCommandTimeout)
	defer cancel()

	if err := conn.Exec(commandCtx, fmt.Sprintf("LISTEN %s", channel)); err != nil {
		return fmt.Errorf("listen on channel %s: %w", channel, err)
	}

	p.logger.DebugContext(ctx, "Listening on Postgres channel", zap.String("channel", channel))
	return nil
}

func (p *PgNotificationListener) unlistenFromChannel(ctx context.Context, conn pgNotificationConn, channel string) error {
	commandCtx, cancel := context.WithTimeout(ctx, listenerCommandTimeout)
	defer cancel()

	if err := conn.Exec(commandCtx, fmt.Sprintf("UNLISTEN %s", channel)); err != nil {
		return fmt.Errorf("unlisten from channel %s: %w", channel, err)
	}

	p.logger.DebugContext(ctx, "Stopped listening on Postgres channel", zap.String("channel", channel))
	return nil
}

func (p *PgNotificationListener) closeConnection(ctx context.Context, state *listenerState) {
	if state.conn == nil {
		return
	}

	closeCtx, cancel := context.WithTimeout(ctx, listenerCommandTimeout)
	defer cancel()

	if err := state.conn.Close(closeCtx); err != nil {
		p.logger.WarnContext(ctx, "Failed to close notification listener connection", zap.Error(err))
	}
	state.conn = nil
}

func (p *PgNotificationListener) signalWake() {
	select {
	case p.wakeCh <- struct{}{}:
	default:
	}
}

func (p *PgNotificationListener) drainWakeSignals() {
	for {
		select {
		case <-p.wakeCh:
		default:
			return
		}
	}
}

func (p *PgNotificationListener) waitForWake() bool {
	select {
	case <-p.wakeCh:
		p.drainWakeSignals()
		return true
	case <-p.stopCh:
		return false
	}
}

func (p *PgNotificationListener) sleepWithJitter(d time.Duration) bool {
	jitter := time.Duration(rand.Int63n(int64(d/2))) - d/4
	sleepDuration := d + jitter

	timer := time.NewTimer(sleepDuration)
	defer timer.Stop()

	select {
	case <-timer.C:
		return true
	case <-p.wakeCh:
		p.drainWakeSignals()
		return true
	case <-p.stopCh:
		return false
	}
}

func (p *PgNotificationListener) isStopping() bool {
	select {
	case <-p.stopCh:
		return true
	default:
		return false
	}
}
