package rbac

import (
	"sync"
	"time"
)

const (
	userCacheMaxSize = 1024
	userCacheTTL     = time.Minute
)

type (
	// UserResolver loads the properties a contextual role expression reads
	// as `user`; nil when the user does not exist
	UserResolver func(userID uint64) map[string]interface{}

	// userCache holds resolved user properties for userCacheTTL, so the
	// permission checks of one request (a record list runs hundreds) look a
	// user up once. A full cache is emptied before the next entry goes in.
	userCache struct {
		mu      sync.RWMutex
		now     func() time.Time
		entries map[uint64]userCacheEntry
	}

	userCacheEntry struct {
		props map[string]interface{}
		at    time.Time
	}
)

func newUserCache() *userCache {
	return &userCache{
		now:     time.Now,
		entries: make(map[uint64]userCacheEntry),
	}
}

func (c *userCache) load(userID uint64) (map[string]interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	e, ok := c.entries[userID]
	if !ok || c.now().Sub(e.at) >= userCacheTTL {
		return nil, false
	}

	return e.props, true
}

func (c *userCache) store(userID uint64, props map[string]interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= userCacheMaxSize {
		c.entries = make(map[uint64]userCacheEntry)
	}

	c.entries[userID] = userCacheEntry{props: props, at: c.now()}
}

func (c *userCache) delete(userID uint64) {
	if c == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.entries, userID)
}

// resolver wraps fn with the cache; nil when fn is, fn itself without a cache
func (c *userCache) resolver(fn UserResolver) UserResolver {
	if fn == nil || c == nil {
		return fn
	}

	return func(userID uint64) map[string]interface{} {
		if props, ok := c.load(userID); ok {
			return props
		}

		props := fn(userID)
		c.store(userID, props)
		return props
	}
}
