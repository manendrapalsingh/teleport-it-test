package utils

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestGetMaxPayloadSize(t *testing.T) {
	logger := zap.NewNop()

	t.Run("default value when env not set", func(t *testing.T) {
		os.Unsetenv("MAX_PAYLOAD_SIZE")
		result := GetMaxPayloadSize(logger)
		expected := int64(10 * 1024 * 1024)
		assert.Equal(t, expected, result)
	})

	t.Run("custom value from env", func(t *testing.T) {
		os.Setenv("MAX_PAYLOAD_SIZE", "20")
		defer os.Unsetenv("MAX_PAYLOAD_SIZE")
		result := GetMaxPayloadSize(logger)
		expected := int64(20 * 1024 * 1024)
		assert.Equal(t, expected, result)
	})

	t.Run("invalid env value should use default", func(t *testing.T) {
		os.Setenv("MAX_PAYLOAD_SIZE", "invalid")
		defer os.Unsetenv("MAX_PAYLOAD_SIZE")
		result := GetMaxPayloadSize(logger)
		expected := int64(10 * 1024 * 1024)
		assert.Equal(t, expected, result)
	})

	t.Run("zero env value should use default", func(t *testing.T) {
		os.Setenv("MAX_PAYLOAD_SIZE", "0")
		defer os.Unsetenv("MAX_PAYLOAD_SIZE")
		result := GetMaxPayloadSize(logger)
		expected := int64(10 * 1024 * 1024)
		assert.Equal(t, expected, result)
	})

	t.Run("negative env value should use default", func(t *testing.T) {
		os.Setenv("MAX_PAYLOAD_SIZE", "-5")
		defer os.Unsetenv("MAX_PAYLOAD_SIZE")
		result := GetMaxPayloadSize(logger)
		expected := int64(10 * 1024 * 1024)
		assert.Equal(t, expected, result)
	})
}

func TestValidationError(t *testing.T) {
	t.Run("error message should be returned", func(t *testing.T) {
		err := &ValidationError{Message: "Test error message"}
		assert.Equal(t, "Test error message", err.Error())
	})
}
