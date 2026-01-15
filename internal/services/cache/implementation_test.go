package cache

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"teleport-it/internal/model"
)

func TestGenerateCacheKey(t *testing.T) {
	logger := zap.NewNop()

	t.Run("same orders produce same key", func(t *testing.T) {
		truckID := "truck-123"
		orders := []model.Order{
			{ID: "ord-001"},
			{ID: "ord-002"},
		}

		key1 := GenerateCacheKey(truckID, orders, logger)
		key2 := GenerateCacheKey(truckID, orders, logger)

		assert.Equal(t, key1, key2)
	})

	t.Run("different order order produces same key", func(t *testing.T) {
		truckID := "truck-123"
		orders1 := []model.Order{
			{ID: "ord-001"},
			{ID: "ord-002"},
		}
		orders2 := []model.Order{
			{ID: "ord-002"},
			{ID: "ord-001"},
		}

		key1 := GenerateCacheKey(truckID, orders1, logger)
		key2 := GenerateCacheKey(truckID, orders2, logger)

		assert.Equal(t, key1, key2)
	})

	t.Run("different truck IDs produce different keys", func(t *testing.T) {
		orders := []model.Order{
			{ID: "ord-001"},
			{ID: "ord-002"},
		}

		key1 := GenerateCacheKey("truck-123", orders, logger)
		key2 := GenerateCacheKey("truck-456", orders, logger)

		assert.NotEqual(t, key1, key2)
	})

	t.Run("different orders produce different keys", func(t *testing.T) {
		truckID := "truck-123"
		orders1 := []model.Order{
			{ID: "ord-001"},
		}
		orders2 := []model.Order{
			{ID: "ord-002"},
		}

		key1 := GenerateCacheKey(truckID, orders1, logger)
		key2 := GenerateCacheKey(truckID, orders2, logger)

		assert.NotEqual(t, key1, key2)
	})

	t.Run("empty orders", func(t *testing.T) {
		truckID := "truck-123"
		orders := []model.Order{}

		key := GenerateCacheKey(truckID, orders, logger)

		assert.NotEmpty(t, key)
		assert.Contains(t, key, "optimize:")
	})

	t.Run("key format should be consistent", func(t *testing.T) {
		truckID := "truck-123"
		orders := []model.Order{
			{ID: "ord-001"},
		}

		key := GenerateCacheKey(truckID, orders, logger)

		assert.Contains(t, key, "optimize:")
		assert.Len(t, key, len("optimize:")+40) // SHA1 hex is 40 chars
	})
}

func TestSetCache(t *testing.T) {
	logger := zap.NewNop()

	// Initialize cache
	err := Init(logger)
	require.NoError(t, err)

	t.Run("set cache value", func(t *testing.T) {
		key := "test-key-1"
		value := []byte("test value")

		err := SetCache(key, value, CacheTTL, logger)
		assert.NoError(t, err)

		// Verify it was set
		retrieved, err := GetCache(key, logger)
		assert.NoError(t, err)
		assert.Equal(t, value, retrieved)
	})

	t.Run("set cache with different values", func(t *testing.T) {
		key1 := "test-key-2"
		key2 := "test-key-3"
		value1 := []byte("value 1")
		value2 := []byte("value 2")

		err1 := SetCache(key1, value1, CacheTTL, logger)
		err2 := SetCache(key2, value2, CacheTTL, logger)

		assert.NoError(t, err1)
		assert.NoError(t, err2)

		retrieved1, err := GetCache(key1, logger)
		assert.NoError(t, err)
		assert.Equal(t, value1, retrieved1)

		retrieved2, err := GetCache(key2, logger)
		assert.NoError(t, err)
		assert.Equal(t, value2, retrieved2)
	})
}

func TestGetCache(t *testing.T) {
	logger := zap.NewNop()

	// Initialize cache
	err := Init(logger)
	require.NoError(t, err)

	t.Run("get existing cache value", func(t *testing.T) {
		key := "test-key-4"
		value := []byte("test value")

		err := SetCache(key, value, CacheTTL, logger)
		require.NoError(t, err)

		retrieved, err := GetCache(key, logger)
		assert.NoError(t, err)
		assert.Equal(t, value, retrieved)
	})

	t.Run("cache miss scenario", func(t *testing.T) {
		key := "non-existent-key"

		retrieved, err := GetCache(key, logger)
		assert.Error(t, err)
		assert.Nil(t, retrieved)
		assert.Contains(t, err.Error(), "cache not found")
	})

	t.Run("get after set", func(t *testing.T) {
		key := "test-key-5"
		value := []byte("another test value")

		// First, ensure it doesn't exist
		_, err := GetCache(key, logger)
		assert.Error(t, err)

		// Set it
		err = SetCache(key, value, CacheTTL, logger)
		require.NoError(t, err)

		// Now get it
		retrieved, err := GetCache(key, logger)
		assert.NoError(t, err)
		assert.Equal(t, value, retrieved)
	})
}

func TestSetCacheAndGetCache_Integration(t *testing.T) {
	logger := zap.NewNop()

	// Initialize cache
	err := Init(logger)
	require.NoError(t, err)

	t.Run("set and get JSON value", func(t *testing.T) {
		key := "test-key-json"
		jsonValue := []byte(`{"truck_id":"truck-123","selected_order_ids":["ord-001"]}`)

		err := SetCache(key, jsonValue, CacheTTL, logger)
		require.NoError(t, err)

		retrieved, err := GetCache(key, logger)
		assert.NoError(t, err)
		assert.Equal(t, jsonValue, retrieved)
	})

	t.Run("overwrite existing cache value", func(t *testing.T) {
		key := "test-key-overwrite"
		value1 := []byte("first value")
		value2 := []byte("second value")

		err := SetCache(key, value1, CacheTTL, logger)
		require.NoError(t, err)

		retrieved1, err := GetCache(key, logger)
		assert.NoError(t, err)
		assert.Equal(t, value1, retrieved1)

		err = SetCache(key, value2, CacheTTL, logger)
		require.NoError(t, err)

		retrieved2, err := GetCache(key, logger)
		assert.NoError(t, err)
		assert.Equal(t, value2, retrieved2)
	})
}
