package utils

import (
	"os"
	"strconv"

	"time"

	"go.uber.org/zap"
)

type orderWindow struct {
	pickup   time.Time
	delivery time.Time
	// orderIdx int
	orderID string
}

type ValidationError struct {
	Message string
}

func GetMaxPayloadSize(log *zap.Logger) int64 {

	value := os.Getenv("MAX_PAYLOAD_SIZE")

	sizeMb, err := strconv.Atoi(value)
	if err != nil || sizeMb <= 0 {
		log.Debug("Invalid MAX_PAYLOAD_SIZE value, using default value of 10MB")
		return 10 * 1024 * 1024
	}

	log.Info("MAX_PAYLOAD_SIZE value is set to", zap.Int("size", sizeMb*1024*1024))
	return int64(sizeMb * 1024 * 1024)
}

func (e *ValidationError) Error() string {
	return e.Message
}
