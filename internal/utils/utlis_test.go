package utils

import (
	"os"
	"testing"
	"time"

	"teleport-it/internal/model"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestAreCompatible(t *testing.T) {
	logger := zap.NewNop()

	pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
	delivery1, _ := time.Parse("2006-01-02", "2025-12-09")
	pickup2, _ := time.Parse("2006-01-02", "2025-12-04")
	delivery2, _ := time.Parse("2006-01-02", "2025-12-10")
	pickup3, _ := time.Parse("2006-01-02", "2025-12-06")
	delivery3, _ := time.Parse("2006-01-02", "2025-12-08")
	pickup4, _ := time.Parse("2006-01-02", "2025-12-07")
	delivery4, _ := time.Parse("2006-01-02", "2025-12-09")

	t.Run("empty orders should return false", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{}
		result := AreCompatible(orders, logger)
		assert.False(t, result)
	})

	t.Run("single order should return true", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:          "ord-001",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    false,
				Pickup:      pickup1,
				Delivery:    delivery1,
			},
		}
		result := AreCompatible(orders, logger)
		assert.True(t, result)
	})

	t.Run("multiple compatible orders should return true", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:          "ord-001",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    false,
				Pickup:      pickup1,
				Delivery:    delivery1,
			},
			{
				ID:          "ord-002",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    false,
				Pickup:      pickup2,
				Delivery:    delivery2,
			},
		}
		result := AreCompatible(orders, logger)
		assert.True(t, result)
	})

	t.Run("different origins should return false", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:          "ord-001",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    false,
				Pickup:      pickup1,
				Delivery:    delivery1,
			},
			{
				ID:          "ord-002",
				Origin:      "New York, NY",
				Destination: "Dallas, TX",
				IsHazmat:    false,
				Pickup:      pickup2,
				Delivery:    delivery2,
			},
		}
		result := AreCompatible(orders, logger)
		assert.False(t, result)
	})

	t.Run("different destinations should return false", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:          "ord-001",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    false,
				Pickup:      pickup1,
				Delivery:    delivery1,
			},
			{
				ID:          "ord-002",
				Origin:      "Los Angeles, CA",
				Destination: "Chicago, IL",
				IsHazmat:    false,
				Pickup:      pickup2,
				Delivery:    delivery2,
			},
		}
		result := AreCompatible(orders, logger)
		assert.False(t, result)
	})

	t.Run("mixed hazmat should return false", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:          "ord-001",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    false,
				Pickup:      pickup1,
				Delivery:    delivery1,
			},
			{
				ID:          "ord-003",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    true,
				Pickup:      pickup3,
				Delivery:    delivery3,
			},
		}
		result := AreCompatible(orders, logger)
		assert.False(t, result)
	})

	t.Run("all hazmat orders should be compatible", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:          "ord-003",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    true,
				Pickup:      pickup3,
				Delivery:    delivery3,
			},
			{
				ID:          "ord-004",
				Origin:      "Los Angeles, CA",
				Destination: "Dallas, TX",
				IsHazmat:    true,
				Pickup:      pickup4,
				Delivery:    delivery4,
			},
		}
		result := AreCompatible(orders, logger)
		assert.True(t, result)
	})
}

func TestValidateCapacity(t *testing.T) {
	truck := model.Truck{
		ID:            "truck-123",
		MaxWeightLbs:  44000,
		MaxVolumeCuft: 3000,
	}

	t.Run("valid capacity within limits", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:     "ord-001",
				Weight: 18000,
				Volume: 1200,
			},
			{
				ID:     "ord-002",
				Weight: 12000,
				Volume: 900,
			},
		}
		result := ValidateCapacity(truck, orders)
		assert.True(t, result)
	})

	t.Run("exceeds weight limit", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:     "ord-001",
				Weight: 30000,
				Volume: 1000,
			},
			{
				ID:     "ord-002",
				Weight: 20000,
				Volume: 500,
			},
		}
		result := ValidateCapacity(truck, orders)
		assert.False(t, result)
	})

	t.Run("exceeds volume limit", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:     "ord-001",
				Weight: 10000,
				Volume: 2000,
			},
			{
				ID:     "ord-002",
				Weight: 10000,
				Volume: 1500,
			},
		}
		result := ValidateCapacity(truck, orders)
		assert.False(t, result)
	})

	t.Run("exceeds both limits", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:     "ord-001",
				Weight: 30000,
				Volume: 2000,
			},
			{
				ID:     "ord-002",
				Weight: 20000,
				Volume: 1500,
			},
		}
		result := ValidateCapacity(truck, orders)
		assert.False(t, result)
	})

	t.Run("empty orders should return true", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{}
		result := ValidateCapacity(truck, orders)
		assert.True(t, result)
	})

	t.Run("exact capacity limits should return true", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:     "ord-001",
				Weight: 44000,
				Volume: 3000,
			},
		}
		result := ValidateCapacity(truck, orders)
		assert.True(t, result)
	})

	t.Run("single order exceeding weight during accumulation should return false", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				ID:     "ord-001",
				Weight: 20000,
				Volume: 1000,
			},
			{
				ID:     "ord-002",
				Weight: 25000,
				Volume: 1000,
			},
		}
		result := ValidateCapacity(truck, orders)
		assert.False(t, result)
	})
}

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

func TestHasTimeConflict(t *testing.T) {
	logger := zap.NewNop()

	t.Run("empty orders should return false", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{}
		result := HasTimeConflict(orders, logger)
		assert.False(t, result)
	})

	t.Run("single order should return false", func(t *testing.T) {
		pickup, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery, _ := time.Parse("2006-01-02", "2025-12-09")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup,
				Delivery: delivery,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.False(t, result)
	})

	t.Run("two orders with no conflict should return true", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-09")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-10")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-15")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.True(t, result)
	})

	t.Run("two orders with overlapping windows should return false", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-12")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-08")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-15")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.False(t, result)
	})

	t.Run("two orders with pickup equal to previous delivery should return false", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-09")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-09")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-12")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.False(t, result)
	})

	t.Run("two orders with pickup before previous delivery should return false", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-12")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-07")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-15")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.False(t, result)
	})

	t.Run("pickup date after delivery date should return true", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-10")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-05")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-15")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-20")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.True(t, result)
	})

	t.Run("multiple orders with no conflicts should return true", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-09")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-10")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-15")
		pickup3, _ := time.Parse("2006-01-02", "2025-12-16")
		delivery3, _ := time.Parse("2006-01-02", "2025-12-20")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
			{
				ID:       "ord-003",
				Pickup:   pickup3,
				Delivery: delivery3,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.True(t, result)
	})

	t.Run("multiple orders with conflicts should return true", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-09")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-10")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-12")
		pickup3, _ := time.Parse("2006-01-02", "2025-12-13")
		delivery3, _ := time.Parse("2006-01-02", "2025-12-17")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
			{
				ID:       "ord-003",
				Pickup:   pickup3,
				Delivery: delivery3,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.True(t, result)
	})

	t.Run("orders that need sorting should still detect conflicts correctly", func(t *testing.T) {
		// Orders are not in chronological order
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-09")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-10")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-15")
		pickup3, _ := time.Parse("2006-01-02", "2025-12-16")
		delivery3, _ := time.Parse("2006-01-02", "2025-12-20")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-003",
				Pickup:   pickup3,
				Delivery: delivery3,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.True(t, result)
	})

	t.Run("orders with same pickup and delivery dates should return false", func(t *testing.T) {
		pickup, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery, _ := time.Parse("2006-01-02", "2025-12-05")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup,
				Delivery: delivery,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup,
				Delivery: delivery,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.False(t, result)
	})

	t.Run("orders with consecutive non-overlapping windows should return true", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-09")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-10")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-14")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.True(t, result)
	})

	t.Run("order completely within another order's window should return false", func(t *testing.T) {
		pickup1, _ := time.Parse("2006-01-02", "2025-12-05")
		delivery1, _ := time.Parse("2006-01-02", "2025-12-15")
		pickup2, _ := time.Parse("2006-01-02", "2025-12-08")
		delivery2, _ := time.Parse("2006-01-02", "2025-12-12")
		orders := []model.PreOptimizedOrder{
			{
				ID:       "ord-001",
				Pickup:   pickup1,
				Delivery: delivery1,
			},
			{
				ID:       "ord-002",
				Pickup:   pickup2,
				Delivery: delivery2,
			},
		}
		result := HasTimeConflict(orders, logger)
		assert.False(t, result)
	})
}
