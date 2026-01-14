package optimizer

import (
	"encoding/json"
	"teleport-it/internal/model"
	"teleport-it/internal/services/cache"
	"teleport-it/internal/utils"

	"go.uber.org/zap"
)

func optimize(truck model.Truck, orders []model.Order, log *zap.Logger) model.Response {
	n := len(orders)

	if n == 0 {
		log.Debug("No orders to optimize for truck", zap.String("truck_id", truck.ID))
		return model.Response{
			TruckID:           truck.ID,
			SelectedOrdersIDs: []string{},
			TotalPayoutCents:  0,
			TotalWeightLbs:    0,
			TotalVolumeCuft:   0,
		}
	}

	if n > 22 {
		log.Debug("Too many orders to optimize for truck", zap.String("truck_id", truck.ID), zap.Int("order_count", n))
	}

	maxMask := 1 << n
	bestPayout := int64(0)
	bestMask := 0

	for mask := 1; mask < maxMask; mask++ {

		selectedOrders := getOrderFromMask(mask, orders)

		if utils.AreCompatible(selectedOrders, log) && utils.ValidateCapacity(truck, selectedOrders) {
			payout := calculatePayout(selectedOrders)
			if payout > bestPayout {
				bestPayout = payout
				bestMask = mask
			}
		}

	}

	if bestMask == 0 {
		log.Debug("No valid combination found for truck", zap.String("truck_id", truck.ID))
		return model.Response{
			TruckID:           truck.ID,
			SelectedOrdersIDs: []string{},
			TotalPayoutCents:  0,
			TotalWeightLbs:    0,
			TotalVolumeCuft:   0,
			WeightUtilization: 0.0,
			VolumeUtilization: 0.0,
		}
	}

	selectedOrders := getOrderFromMask(bestMask, orders)
	totalWeight, totalVolume, totalPayout := calculateTotalStats(selectedOrders)

	selectedOrdersIDs := make([]string, len(selectedOrders))
	for i, order := range selectedOrders {
		selectedOrdersIDs[i] = order.ID
	}

	log.Debug("Best combination found", zap.Int("order_count", len(selectedOrders)), zap.Int64("total_payout", totalPayout), zap.Int64("total_weight", totalWeight), zap.Int64("total_volume", totalVolume), zap.String("truck_id", truck.ID))

	return model.Response{
		TruckID:           truck.ID,
		SelectedOrdersIDs: selectedOrdersIDs,
		TotalPayoutCents:  totalPayout,
		TotalWeightLbs:    totalWeight,
		TotalVolumeCuft:   totalVolume,
		WeightUtilization: (float64(totalWeight) * 100.0) / float64(truck.MaxWeightLbs),
		VolumeUtilization: (float64(totalVolume) * 100.0) / float64(truck.MaxVolumeCuft),
	}
}

func getOrderFromMask(mask int, orders []model.Order) []model.Order {

	var selectedOrders []model.Order
	for i := 0; i < len(orders); i++ {
		if mask&(1<<i) != 0 {
			selectedOrders = append(selectedOrders, orders[i])
		}
	}

	return selectedOrders
}

func calculatePayout(orders []model.Order) int64 {

	var totalPayout int64
	for _, order := range orders {
		totalPayout += order.PayoutCents
	}

	return totalPayout
}

func calculateTotalStats(orders []model.Order) (int64, int64, int64) {
	var totalWeight int64
	var totalVolume int64
	var totalPayout int64

	for _, order := range orders {
		totalWeight += order.WeightLbs
		totalVolume += order.VolumeCuft
		totalPayout += order.PayoutCents
	}

	return totalWeight, totalVolume, totalPayout
}

func GetOptimizedOrders(truck model.Truck, orders []model.Order, log *zap.Logger) model.Response {

	var response model.Response

	key := cache.GenerateCacheKey(truck.ID, orders, log)

	cacheValue, err := cache.GetCache(key, log)
	if err == nil {
		log.Debug("Cache hit for truck", zap.String("truck_id", truck.ID))
		if err := json.Unmarshal(cacheValue, &response); err == nil {
			return response
		}
		log.Error("Failed to unmarshal cache value", zap.Error(err))
	}

	resp := optimize(truck, orders, log)

	respBytes, err := json.Marshal(resp)
	if err != nil {
		log.Error("Failed to marshal response for cache", zap.Error(err))
	} else {
		cache.SetCache(key, respBytes, cache.CacheTTL, log)
	}

	return resp
}
