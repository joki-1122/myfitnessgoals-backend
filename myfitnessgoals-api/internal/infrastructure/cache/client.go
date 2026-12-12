package cache

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Client interface {
	Set(ctx context.Context, key string, value any, expiration time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Remove(ctx context.Context, key string) error
}

type cacheEntry struct {
	value     string
	expiresAt time.Time
}

type client struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	stopGC  chan struct{}
}

func NewClient() Client {
	c := &client{
		entries: make(map[string]cacheEntry),
		stopGC:  make(chan struct{}),
	}

	// Start background cleanup goroutine
	go c.gcLoop()

	return c
}

func (c *client) gcLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.cleanup()
		case <-c.stopGC:
			return
		}
	}
}

func (c *client) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, entry := range c.entries {
		if now.After(entry.expiresAt) {
			delete(c.entries, key)
		}
	}
}

func (c *client) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var strValue string
	switch v := value.(type) {
	case []byte:
		strValue = string(v)
	case string:
		strValue = v
	default:
		strValue = fmt.Sprintf("%v", v)
	}

	c.entries[key] = cacheEntry{
		value:     strValue,
		expiresAt: time.Now().Add(expiration),
	}
	return nil
}

func (c *client) Get(ctx context.Context, key string) (string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.entries[key]
	if !exists {
		return "", nil
	}

	if time.Now().After(entry.expiresAt) {
		return "", nil
	}

	return entry.value, nil
}

func (c *client) Remove(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.entries, key)
	return nil
}
