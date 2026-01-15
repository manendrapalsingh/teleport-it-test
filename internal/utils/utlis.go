package utils

import (
	"os"
	"strconv"
	"teleport-it/internal/model"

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

func AreCompatible(order []model.PreOptimizedOrder, log *zap.Logger) bool {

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

	return !HasTimeConflict(order, log)
}

func HasTimeConflict(orders []model.PreOptimizedOrder, log *zap.Logger) bool {

	if len(orders) <= 1 {
		return false
	}

	windows := make([]orderWindow, 0, len(orders))

	for _, order := range orders {

		if order.Pickup.After(order.Delivery) {
			log.Debug("Order pickup date is after delivery date", zap.String("order_id", order.ID), zap.Time("pickup_date", order.Pickup), zap.Time("delivery_date", order.Delivery))
			return true
		}

		windows = append(windows, orderWindow{
			pickup:   order.Pickup,
			delivery: order.Delivery,
			orderID:  order.ID,
		})
	}

	latestPickup := windows[0].pickup
	earliestDelivery := windows[0].delivery

	for i := 1; i < len(windows); i++ {

		if windows[i].pickup.After(latestPickup) {
			latestPickup = windows[i].pickup
		}
		if windows[i].delivery.Before(earliestDelivery) {
			earliestDelivery = windows[i].delivery
		}
	}

	if latestPickup.After(earliestDelivery) {
		log.Info("Orders cannot be done in one trip, no overlapping window",
			zap.Time("latest_pickup", latestPickup), zap.Time("earliest_delivery", earliestDelivery))
		return true
	}

	return false

}

func ValidateCapacity(truck model.Truck, orders []model.PreOptimizedOrder) bool {

	var totalWeight int64
	var totalVolume int64

	for _, order := range orders {
		totalWeight += order.Weight
		totalVolume += order.Volume

		if totalWeight > truck.MaxWeightLbs || totalVolume > truck.MaxVolumeCuft {
			return false
		}
	}

	return totalWeight <= truck.MaxWeightLbs && totalVolume <= truck.MaxVolumeCuft
}

func (e *ValidationError) Error() string {
	return e.Message
}
