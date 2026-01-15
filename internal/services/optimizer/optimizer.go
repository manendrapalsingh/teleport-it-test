package optimizer

import (
	"encoding/json"
	"math/bits"
	"teleport-it/internal/model"
	"teleport-it/internal/services/cache"
	"time"

	"go.uber.org/zap"
)

// var TestOptimizeOrders = optimize

type maskState struct {
	weight           int64
	volume           int64
	payout           int64
	valid            bool
	origin           string
	dest             string
	hazmat           bool
	latestPickup     time.Time
	earliestDelivery time.Time
}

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

	preOrders := make([]model.PreOptimizedOrder, n)
	for i, o := range orders {
		pickup, err1 := time.Parse("2006-01-02", o.PickupDate)
		delivery, err2 := time.Parse("2006-01-02", o.DeliveryDate)
		if err1 != nil || err2 != nil {
			log.Error("Invalid date format", zap.Error(err1), zap.Error(err2))
			return model.Response{
				TruckID:           truck.ID,
				SelectedOrdersIDs: []string{},
				TotalPayoutCents:  0,
				TotalWeightLbs:    0,
				TotalVolumeCuft:   0,
			}

		}

		preOrders[i] = model.PreOptimizedOrder{
			Payout:      o.PayoutCents,
			Weight:      o.WeightLbs,
			Volume:      o.VolumeCuft,
			Pickup:      pickup,
			Delivery:    delivery,
			Origin:      o.Origin,
			Destination: o.Destination,
			IsHazmat:    o.IsHazmat,
			ID:          o.ID,
		}
	}

	maxMask := 1 << n
	bestPayout := int64(0)
	bestMask := 0

	state := make([]maskState, maxMask)
	state[0].valid = true

	for mask := 1; mask < maxMask; mask++ {

		lsb := mask & -mask

		orderIdx := bits.TrailingZeros(uint(lsb))

		prev := mask ^ lsb

		if !state[prev].valid {
			continue
		}
		prevState := state[prev]
		order := preOrders[orderIdx]

		newState := prevState

		if prev == 0 {
			newState.weight = order.Weight
			newState.volume = order.Volume
			newState.payout = order.Payout
			newState.origin = order.Origin
			newState.dest = order.Destination
			newState.hazmat = order.IsHazmat
			newState.latestPickup = order.Pickup
			newState.earliestDelivery = order.Delivery

			if newState.weight > truck.MaxWeightLbs || newState.volume > truck.MaxVolumeCuft {
				continue
			}

			if order.Pickup.After(order.Delivery) {
				continue
			}
			newState.valid = true
		} else {

			if prevState.origin != order.Origin || prevState.dest != order.Destination || prevState.hazmat != order.IsHazmat {
				continue
			}

			newState.weight = prevState.weight + order.Weight
			newState.volume = prevState.volume + order.Volume
			newState.payout = prevState.payout + order.Payout

			if newState.weight > truck.MaxWeightLbs || newState.volume > truck.MaxVolumeCuft {
				continue
			}

			if order.Pickup.After(prevState.latestPickup) {
				newState.latestPickup = order.Pickup
			} else {
				newState.latestPickup = prevState.latestPickup
			}

			if order.Delivery.Before(prevState.earliestDelivery) {
				newState.earliestDelivery = order.Delivery
			} else {
				newState.earliestDelivery = prevState.earliestDelivery
			}

			if newState.latestPickup.After(newState.earliestDelivery) {
				continue
			}

			if order.Pickup.After(order.Delivery) {
				continue
			}
			newState.valid = true
		}

		state[mask] = newState

		if newState.valid && newState.payout > bestPayout {
			bestPayout = newState.payout
			bestMask = mask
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

	selectedOrders := getOrderFromMask(bestMask, preOrders)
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

func getOrderFromMask(mask int, orders []model.PreOptimizedOrder) []model.PreOptimizedOrder {

	var selectedOrders []model.PreOptimizedOrder
	for i := 0; i < len(orders); i++ {
		if mask&(1<<i) != 0 {
			selectedOrders = append(selectedOrders, orders[i])
		}
	}

	return selectedOrders
}

func calculatePayout(orders []model.PreOptimizedOrder) int64 {

	var totalPayout int64
	for _, order := range orders {
		totalPayout += order.Payout
	}

	return totalPayout
}

func calculateTotalStats(orders []model.PreOptimizedOrder) (int64, int64, int64) {
	var totalWeight int64
	var totalVolume int64
	var totalPayout int64

	for _, order := range orders {
		totalWeight += order.Weight
		totalVolume += order.Volume
		totalPayout += order.Payout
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
