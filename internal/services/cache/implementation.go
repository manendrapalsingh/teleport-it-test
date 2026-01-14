package cache

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"teleport-it/internal/model"
	"time"

	"go.uber.org/zap"
)

func GenerateCacheKey(truckID string, orders []model.Order, log *zap.Logger) string {

	log.Debug("Generating cache key", zap.String("truck_id", truckID), zap.Int("order_count", len(orders)))
	ids := make([]string, len(orders))

	for idx, order := range orders {
		ids[idx] = order.ID
	}

	sort.Strings(ids)
	combined := truckID + "|" + strings.Join(ids, ",")
	hash := sha1.Sum([]byte(combined))

	key := "optimize:" + hex.EncodeToString(hash[:])
	log.Debug("Cache key generated", zap.String("key", key), zap.String("truck_id", truckID), zap.Int("order_count", len(orders)))
	return key
}

func SetCache(key string, value []byte, ttl time.Duration, log *zap.Logger) error {
	log.Debug("Setting the optimization result in cache for the truck", zap.String("truck_id", key))
	Cache.Set(key, value, ttl)
	return nil
}

func GetCache(key string, log *zap.Logger) ([]byte, error) {
	value, found := Cache.Get(key)
	if !found {
		log.Debug("Cache not found for the truck", zap.String("truck_id", key))
		return nil, errors.New("cache not found")
	}
	log.Debug("Cache found for the truck", zap.String("truck_id", key))
	return value.([]byte), nil
}
