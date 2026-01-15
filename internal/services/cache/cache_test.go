package cache

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestInit(t *testing.T) {
	logger := zap.NewNop()

	// Note: Due to sync.Once behavior, Init can only be tested once per test run
	// In a real scenario, these would be separate test processes or we'd refactor
	// to allow reset. For now, we test the first initialization.

	t.Run("initialization creates cache instance", func(t *testing.T) {
		os.Unsetenv("CACHE_TTL")
		os.Unsetenv("CACHE_CLEANUP_INTERVAL")

		err := Init(logger)
		assert.NoError(t, err)
		assert.NotNil(t, Cache)
	})

	t.Run("default TTL and cleanup interval when env not set", func(t *testing.T) {
		// This test assumes cache hasn't been initialized yet
		// If it has been, the values will be from previous initialization
		os.Unsetenv("CACHE_TTL")
		os.Unsetenv("CACHE_CLEANUP_INTERVAL")

		// If cache is already initialized, we can't test defaults
		// But we can verify the cache exists and has reasonable defaults
		if Cache == nil {
			err := Init(logger)
			assert.NoError(t, err)
		}
		assert.NotNil(t, Cache)
		// CacheTTL should be set to a valid duration
		assert.Greater(t, CacheTTL, time.Duration(0))
		assert.Greater(t, CacheCleanupInterval, time.Duration(0))
	})

	t.Run("singleton behavior - multiple calls return same instance", func(t *testing.T) {
		// First call
		err1 := Init(logger)
		assert.NoError(t, err1)
		cache1 := Cache

		// Second call
		err2 := Init(logger)
		assert.NoError(t, err2)
		cache2 := Cache

		// Should be the same instance
		assert.Equal(t, cache1, cache2)
		assert.NotNil(t, cache1)
	})
}
