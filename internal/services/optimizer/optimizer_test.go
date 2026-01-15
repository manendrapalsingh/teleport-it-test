package optimizer

import (
	"testing"
	"time"

	"teleport-it/internal/model"
	"teleport-it/internal/services/cache"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestOptimize(t *testing.T) {
	logger := zap.NewNop()

	// Initialize cache for tests
	err := cache.Init(logger)
	require.NoError(t, err)

	t.Run("empty orders should return empty response", func(t *testing.T) {
		truck := model.Truck{
			ID:            "truck-123",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		}
		orders := []model.Order{}

		result := optimize(truck, orders, logger)

		assert.Equal(t, "truck-123", result.TruckID)
		assert.Empty(t, result.SelectedOrdersIDs)
		assert.Equal(t, int64(0), result.TotalPayoutCents)
		assert.Equal(t, int64(0), result.TotalWeightLbs)
		assert.Equal(t, int64(0), result.TotalVolumeCuft)
		assert.Equal(t, 0.0, result.WeightUtilization)
		assert.Equal(t, 0.0, result.VolumeUtilization)
	})

	t.Run("single order that fits", func(t *testing.T) {
		truck := model.Truck{
			ID:            "truck-123",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		}
		orders := []model.Order{
			{
				ID:           "ord-001",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
		}

		result := optimize(truck, orders, logger)

		assert.Equal(t, "truck-123", result.TruckID)
		assert.Equal(t, []string{"ord-001"}, result.SelectedOrdersIDs)
		assert.Equal(t, int64(250000), result.TotalPayoutCents)
		assert.Equal(t, int64(18000), result.TotalWeightLbs)
		assert.Equal(t, int64(1200), result.TotalVolumeCuft)
		expectedWeightUtil := (float64(18000) * 100.0) / float64(44000)
		expectedVolumeUtil := (float64(1200) * 100.0) / float64(3000)
		assert.InDelta(t, expectedWeightUtil, result.WeightUtilization, 0.01)
		assert.InDelta(t, expectedVolumeUtil, result.VolumeUtilization, 0.01)
	})

	t.Run("multiple orders - optimal selection", func(t *testing.T) {
		truck := model.Truck{
			ID:            "truck-123",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		}
		orders := []model.Order{
			{
				ID:           "ord-001",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
			{
				ID:           "ord-002",
				PayoutCents:  180000,
				WeightLbs:    12000,
				VolumeCuft:   900,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-04",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
			{
				ID:           "ord-003",
				PayoutCents:  320000,
				WeightLbs:    30000,
				VolumeCuft:   1800,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-06",
				DeliveryDate: "2025-12-08",
				IsHazmat:     true,
			},
		}

		result := optimize(truck, orders, logger)

		assert.Equal(t, "truck-123", result.TruckID)
		assert.Contains(t, result.SelectedOrdersIDs, "ord-001")
		assert.Contains(t, result.SelectedOrdersIDs, "ord-002")
		assert.Equal(t, int64(430000), result.TotalPayoutCents)
		assert.Equal(t, int64(30000), result.TotalWeightLbs)
		assert.Equal(t, int64(2100), result.TotalVolumeCuft)
		expectedWeightUtil := (float64(30000) * 100.0) / float64(44000)
		expectedVolumeUtil := (float64(2100) * 100.0) / float64(3000)
		assert.InDelta(t, expectedWeightUtil, result.WeightUtilization, 0.01)
		assert.InDelta(t, expectedVolumeUtil, result.VolumeUtilization, 0.01)
	})

	t.Run("no valid combination - all exceed capacity", func(t *testing.T) {
		truck := model.Truck{
			ID:            "truck-123",
			MaxWeightLbs:  10000,
			MaxVolumeCuft: 500,
		}
		orders := []model.Order{
			{
				ID:           "ord-001",
				PayoutCents:  250000,
				WeightLbs:    20000,
				VolumeCuft:   1000,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
		}

		result := optimize(truck, orders, logger)

		assert.Equal(t, "truck-123", result.TruckID)
		assert.Empty(t, result.SelectedOrdersIDs)
		assert.Equal(t, int64(0), result.TotalPayoutCents)
		assert.Equal(t, 0.0, result.WeightUtilization)
		assert.Equal(t, 0.0, result.VolumeUtilization)
	})

	t.Run("maximum revenue selection", func(t *testing.T) {
		truck := model.Truck{
			ID:            "truck-123",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		}
		orders := []model.Order{
			{
				ID:           "ord-001",
				PayoutCents:  100000,
				WeightLbs:    20000,
				VolumeCuft:   1000,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
			{
				ID:           "ord-002",
				PayoutCents:  200000,
				WeightLbs:    20000,
				VolumeCuft:   1000,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-06",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
			{
				ID:           "ord-003",
				PayoutCents:  150000,
				WeightLbs:    20000,
				VolumeCuft:   1000,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-07",
				DeliveryDate: "2025-12-11",
				IsHazmat:     false,
			},
		}

		result := optimize(truck, orders, logger)

		// Should select ord-002 (highest payout) and one other compatible order
		assert.Equal(t, "truck-123", result.TruckID)
		assert.Contains(t, result.SelectedOrdersIDs, "ord-002")
		assert.GreaterOrEqual(t, result.TotalPayoutCents, int64(200000))
	})

	t.Run("hazmat isolation - hazmat and non-hazmat should not be selected together", func(t *testing.T) {
		truck := model.Truck{
			ID:            "truck-123",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		}
		orders := []model.Order{
			{
				ID:           "ord-001",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
			{
				ID:           "ord-003",
				PayoutCents:  320000,
				WeightLbs:    30000,
				VolumeCuft:   1800,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-06",
				DeliveryDate: "2025-12-08",
				IsHazmat:     true,
			},
		}

		result := optimize(truck, orders, logger)

		// Should select either ord-001 or ord-003, but not both
		assert.Equal(t, "truck-123", result.TruckID)
		assert.Len(t, result.SelectedOrdersIDs, 1)
		// Should select the one with higher payout (ord-003)
		assert.Contains(t, result.SelectedOrdersIDs, "ord-003")
	})
}

func TestGetOrderFromMask(t *testing.T) {
	orders := []model.PreOptimizedOrder{
		{ID: "ord-001", Payout: 100000, Weight: 1000, Volume: 100, Pickup: time.Now(), Delivery: time.Now().Add(24 * time.Hour), Origin: "A", Destination: "B", IsHazmat: false},
		{ID: "ord-002", Payout: 200000, Weight: 2000, Volume: 200, Pickup: time.Now(), Delivery: time.Now().Add(24 * time.Hour), Origin: "A", Destination: "B", IsHazmat: false},
		{ID: "ord-003", Payout: 300000, Weight: 3000, Volume: 300, Pickup: time.Now(), Delivery: time.Now().Add(24 * time.Hour), Origin: "A", Destination: "B", IsHazmat: false},
	}

	t.Run("mask 0 should return empty", func(t *testing.T) {
		result := getOrderFromMask(0, orders)
		assert.Empty(t, result)
	})

	t.Run("mask 1 should return first order", func(t *testing.T) {
		result := getOrderFromMask(1, orders)
		assert.Len(t, result, 1)
		assert.Equal(t, "ord-001", result[0].ID)
	})

	t.Run("mask 2 should return second order", func(t *testing.T) {
		result := getOrderFromMask(2, orders)
		assert.Len(t, result, 1)
		assert.Equal(t, "ord-002", result[0].ID)
	})

	t.Run("mask 3 should return first two orders", func(t *testing.T) {
		result := getOrderFromMask(3, orders)
		assert.Len(t, result, 2)
		assert.Equal(t, "ord-001", result[0].ID)
		assert.Equal(t, "ord-002", result[1].ID)
	})

	t.Run("mask 5 should return first and third orders", func(t *testing.T) {
		result := getOrderFromMask(5, orders)
		assert.Len(t, result, 2)
		assert.Equal(t, "ord-001", result[0].ID)
		assert.Equal(t, "ord-003", result[1].ID)
	})

	t.Run("mask 7 should return all orders", func(t *testing.T) {
		result := getOrderFromMask(7, orders)
		assert.Len(t, result, 3)
		assert.Equal(t, "ord-001", result[0].ID)
		assert.Equal(t, "ord-002", result[1].ID)
		assert.Equal(t, "ord-003", result[2].ID)
	})
}

func TestCalculatePayout(t *testing.T) {
	t.Run("empty orders should return 0", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{}
		result := calculatePayout(orders)
		assert.Equal(t, int64(0), result)
	})

	t.Run("single order", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{Payout: 250000},
		}
		result := calculatePayout(orders)
		assert.Equal(t, int64(250000), result)
	})

	t.Run("multiple orders", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{Payout: 250000},
			{Payout: 180000},
			{Payout: 320000},
		}
		result := calculatePayout(orders)
		assert.Equal(t, int64(750000), result)
	})
}

func TestCalculateTotalStats(t *testing.T) {
	t.Run("empty orders", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{}
		weight, volume, payout := calculateTotalStats(orders)
		assert.Equal(t, int64(0), weight)
		assert.Equal(t, int64(0), volume)
		assert.Equal(t, int64(0), payout)
	})

	t.Run("single order", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				Weight: 18000,
				Volume: 1200,
				Payout: 250000,
			},
		}
		weight, volume, payout := calculateTotalStats(orders)
		assert.Equal(t, int64(18000), weight)
		assert.Equal(t, int64(1200), volume)
		assert.Equal(t, int64(250000), payout)
	})

	t.Run("multiple orders", func(t *testing.T) {
		orders := []model.PreOptimizedOrder{
			{
				Weight: 18000,
				Volume: 1200,
				Payout: 250000,
			},
			{
				Weight: 12000,
				Volume: 900,
				Payout: 180000,
			},
		}
		weight, volume, payout := calculateTotalStats(orders)
		assert.Equal(t, int64(30000), weight)
		assert.Equal(t, int64(2100), volume)
		assert.Equal(t, int64(430000), payout)
	})
}

func TestGetOptimizedOrders(t *testing.T) {
	logger := zap.NewNop()

	// Initialize cache
	err := cache.Init(logger)
	require.NoError(t, err)

	truck := model.Truck{
		ID:            "truck-123",
		MaxWeightLbs:  44000,
		MaxVolumeCuft: 3000,
	}

	orders := []model.Order{
		{
			ID:           "ord-001",
			PayoutCents:  250000,
			WeightLbs:    18000,
			VolumeCuft:   1200,
			Origin:       "Los Angeles, CA",
			Destination:  "Dallas, TX",
			PickupDate:   "2025-12-05",
			DeliveryDate: "2025-12-09",
			IsHazmat:     false,
		},
	}

	t.Run("cache miss scenario", func(t *testing.T) {
		// Clear cache first
		cache.Cache.Flush()

		result := GetOptimizedOrders(truck, orders, logger)

		assert.Equal(t, "truck-123", result.TruckID)
		assert.Equal(t, []string{"ord-001"}, result.SelectedOrdersIDs)
		assert.Equal(t, int64(250000), result.TotalPayoutCents)
		expectedWeightUtil := (float64(18000) * 100.0) / float64(44000)
		expectedVolumeUtil := (float64(1200) * 100.0) / float64(3000)
		assert.InDelta(t, expectedWeightUtil, result.WeightUtilization, 0.01)
		assert.InDelta(t, expectedVolumeUtil, result.VolumeUtilization, 0.01)
	})

	t.Run("cache hit scenario", func(t *testing.T) {
		// First call should populate cache
		result1 := GetOptimizedOrders(truck, orders, logger)

		// Second call should hit cache
		result2 := GetOptimizedOrders(truck, orders, logger)

		assert.Equal(t, result1.TruckID, result2.TruckID)
		assert.Equal(t, result1.SelectedOrdersIDs, result2.SelectedOrdersIDs)
		assert.Equal(t, result1.TotalPayoutCents, result2.TotalPayoutCents)
	})

	t.Run("different order order should produce same result", func(t *testing.T) {
		orders1 := []model.Order{
			{ID: "ord-001", PayoutCents: 250000, WeightLbs: 18000, VolumeCuft: 1200,
				Origin: "Los Angeles, CA", Destination: "Dallas, TX",
				PickupDate: "2025-12-05", DeliveryDate: "2025-12-09", IsHazmat: false},
			{ID: "ord-002", PayoutCents: 180000, WeightLbs: 12000, VolumeCuft: 900,
				Origin: "Los Angeles, CA", Destination: "Dallas, TX",
				PickupDate: "2025-12-04", DeliveryDate: "2025-12-10", IsHazmat: false},
		}

		orders2 := []model.Order{
			{ID: "ord-002", PayoutCents: 180000, WeightLbs: 12000, VolumeCuft: 900,
				Origin: "Los Angeles, CA", Destination: "Dallas, TX",
				PickupDate: "2025-12-04", DeliveryDate: "2025-12-10", IsHazmat: false},
			{ID: "ord-001", PayoutCents: 250000, WeightLbs: 18000, VolumeCuft: 1200,
				Origin: "Los Angeles, CA", Destination: "Dallas, TX",
				PickupDate: "2025-12-05", DeliveryDate: "2025-12-09", IsHazmat: false},
		}

		// Clear cache
		cache.Cache.Flush()

		result1 := GetOptimizedOrders(truck, orders1, logger)
		result2 := GetOptimizedOrders(truck, orders2, logger)

		// Results should be the same (same orders, just different order)
		assert.Equal(t, result1.TotalPayoutCents, result2.TotalPayoutCents)
	})
}

func TestGetOptimizedOrders_CacheUnmarshalError(t *testing.T) {
	logger := zap.NewNop()

	// Initialize cache
	err := cache.Init(logger)
	require.NoError(t, err)

	truck := model.Truck{
		ID:            "truck-123",
		MaxWeightLbs:  44000,
		MaxVolumeCuft: 3000,
	}

	orders := []model.Order{
		{
			ID:           "ord-001",
			PayoutCents:  250000,
			WeightLbs:    18000,
			VolumeCuft:   1200,
			Origin:       "Los Angeles, CA",
			Destination:  "Dallas, TX",
			PickupDate:   "2025-12-05",
			DeliveryDate: "2025-12-09",
			IsHazmat:     false,
		},
	}

	// Generate cache key
	key := cache.GenerateCacheKey(truck.ID, orders, logger)

	// Set invalid cache value
	cache.Cache.Set(key, []byte("invalid json"), cache.CacheTTL)

	// Should handle unmarshal error and recompute
	result := GetOptimizedOrders(truck, orders, logger)

	assert.Equal(t, "truck-123", result.TruckID)
	assert.Equal(t, []string{"ord-001"}, result.SelectedOrdersIDs)
	assert.Equal(t, int64(250000), result.TotalPayoutCents)
	expectedWeightUtil := (float64(18000) * 100.0) / float64(44000)
	expectedVolumeUtil := (float64(1200) * 100.0) / float64(3000)
	assert.InDelta(t, expectedWeightUtil, result.WeightUtilization, 0.01)
	assert.InDelta(t, expectedVolumeUtil, result.VolumeUtilization, 0.01)
}
