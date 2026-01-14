package utils

import (
	"os"
	"sort"
	"strconv"
	"teleport-it/internal/model"

	"time"

	"go.uber.org/zap"
)

type orderWindow struct {
	pickup   time.Time
	delivery time.Time
	orderIdx int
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

func AreCompatible(order []model.Order, log *zap.Logger) bool {

	if len(order) == 0 {
		return false
	}

	if len(order) == 1 {
		return true
	}

	origin := order[0].Origin
	destination := order[0].Destination
	isHazmat := order[0].IsHazmat

	for i := 1; i < len(order); i++ {

		if order[i].Origin != origin || order[i].Destination != destination || order[i].IsHazmat != isHazmat {
			return false
		}

	}

	return !hasTimeConflict(order, log)
}

func hasTimeConflict(orders []model.Order, log *zap.Logger) bool {

	if len(orders) <= 1 {
		return false
	}

	windows := make([]orderWindow, 0, len(orders))

	// for idx, order := range orders {

	// 	pickupDate, err1 := time.Parse("2006-01-02", order.PickupDate)
	// 	deliveryDate, err2 := time.Parse("2006-01-02", order.DeliveryDate)

	// 	if err1 != nil || err2 != nil {
	// 		log.Error("Invalid date format", zap.Error(err1), zap.Error(err2))
	// 		return true
	// 	}

	// 	if pickupDate.After(deliveryDate) {
	// 		log.Debug("Order pickup date is after delivery date", zap.String("order_id", order.ID), zap.String("pickup_date", order.PickupDate), zap.String("delivery_date", order.DeliveryDate))
	// 		return true
	// 	}

	// 	windows = append(windows, orderWindow{
	// 		pickup:   pickupDate,
	// 		delivery: deliveryDate,
	// 		orderIdx: idx,
	// 	})
	// }

	sort.Slice(windows, func(i, j int) bool {
		return windows[i].pickup.Before(windows[j].pickup)
	})

	for i := 1; i < len(windows); i++ {

		perv := windows[i-1]
		current := windows[i]

		if current.pickup.Before(perv.delivery) || current.pickup.Equal(perv.delivery) {
			conflictOrder := orders[current.orderIdx]
			log.Info("Time conflict detected", zap.String("order_id", conflictOrder.ID), zap.String("pickup_date", conflictOrder.PickupDate), zap.String("delivery_date", conflictOrder.DeliveryDate))
			return true
		}
	}

	return false

}

func ValidateCapacity(truck model.Truck, orders []model.Order) bool {

	var totalWeight int64
	var totalVolume int64

	for _, order := range orders {
		totalWeight += order.WeightLbs
		totalVolume += order.VolumeCuft

		if totalWeight > truck.MaxWeightLbs || totalVolume > truck.MaxVolumeCuft {
			return false
		}
	}

	return totalWeight <= truck.MaxWeightLbs && totalVolume <= truck.MaxVolumeCuft
}

func (e *ValidationError) Error() string {
	return e.Message
}
