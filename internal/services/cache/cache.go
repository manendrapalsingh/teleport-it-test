package cache

import (
	"os"
	"sync"
	"time"

	gocache "github.com/patrickmn/go-cache"
	"go.uber.org/zap"
)

var (
	Cache     *gocache.Cache
	once      sync.Once
	initError error

	CacheTTL             time.Duration
	CacheCleanupInterval time.Duration
)

func Init(log *zap.Logger) error {

	once.Do(func() {

		cacheTTL := os.Getenv("CACHE_TTL")
		cacheCleanupInterval := os.Getenv("CACHE_CLEANUP_INTERVAL")

		if cacheTTL == "" {
			log.Info("CACHE_TTL is not set using default value of 10 minutes")
			CacheTTL = time.Minute * 10
		} else {
			ttl, err := time.ParseDuration(cacheTTL)
			if err != nil {
				log.Warn("Failed to parse CACHE_TTL, using default value of 10 minutes", zap.Error(err))
				CacheTTL = time.Minute * 10
			} else {
				CacheTTL = ttl
			}
		}

		if cacheCleanupInterval == "" {
			log.Info("CACHE_CLEANUP_INTERVAL is not set using default value of 5 minutes")
			CacheCleanupInterval = time.Minute * 5
		} else {
			interval, err := time.ParseDuration(cacheCleanupInterval)
			if err != nil {
				log.Warn("Failed to parse CACHE_CLEANUP_INTERVAL, using default value of 5 minutes", zap.Error(err))
				CacheCleanupInterval = time.Minute * 5
			} else {
				CacheCleanupInterval = interval
			}
		}

		Cache = gocache.New(CacheTTL, CacheCleanupInterval)

		log.Info(
			"In-memory cache initialized",
			zap.Duration("cache_ttl", CacheTTL),
			zap.Duration("cache_cleanup_interval", CacheCleanupInterval),
		)

	})
	return initError
}
