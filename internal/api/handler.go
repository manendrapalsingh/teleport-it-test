package api

import (
	"encoding/json"
	"net/http"
	"teleport-it/internal/model"
	"teleport-it/internal/services/optimizer"
	"teleport-it/internal/utils"

	"go.uber.org/zap"
)

func OptimizerHandler(w http.ResponseWriter, r *http.Request, log *zap.Logger, maxPayloadSize int64) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.ContentLength > maxPayloadSize {
		http.Error(w, "Payload too large", http.StatusRequestEntityTooLarge)
		return
	}

	var request model.Request
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Error("Invalid request body", zap.Error(err))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := validateRequest(request, log); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		log.Error("Invalid request body", zap.Error(err))
		return
	}

	response := optimizer.GetOptimizedOrders(request.Truck, request.Orders, log)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

}

func validateRequest(request model.Request, log *zap.Logger) error {

	if request.Truck.ID == "" {
		log.Error("Truck ID is required")
		return &utils.ValidationError{Message: "Truck ID is required"}
	}

	if request.Truck.MaxWeightLbs <= 0 {
		log.Error("Max weight is required")
		return &utils.ValidationError{Message: "Max weight is required"}
	}

	if request.Truck.MaxVolumeCuft <= 0 {
		log.Error("Max volume is required")
		return &utils.ValidationError{Message: "Max volume is required"}
	}

	if len(request.Orders) == 0 {
		log.Info("No orders to optimize")
		return nil
	}

	if len(request.Orders) > 22 {
		log.Error("Too many orders to optimize")
		return nil
	}

	for _, order := range request.Orders {
		if order.ID == "" {
			log.Error("Order ID is required")
			return &utils.ValidationError{Message: "Order ID is required"}
		}

		if order.WeightLbs <= 0 {
			log.Error("Weight is required for order", zap.String("order_id", order.ID))
			return &utils.ValidationError{Message: "Weight is required for order"}
		}

		if order.VolumeCuft <= 0 {
			log.Error("Volume is required for order", zap.String("order_id", order.ID))
			return &utils.ValidationError{Message: "Volume is required for order"}
		}

		if order.PayoutCents <= 0 {
			log.Error("Payout is required for order", zap.String("order_id", order.ID))
			return &utils.ValidationError{Message: "Payout is required for order"}
		}

		if order.Origin == "" {
			log.Error("Origin is required for order", zap.String("order_id", order.ID))
			return &utils.ValidationError{Message: "Origin is required for order"}
		}

		if order.Destination == "" {
			log.Error("Destination is required for order", zap.String("order_id", order.ID))
			return &utils.ValidationError{Message: "Destination is required for order"}
		}

		if order.PickupDate == "" {
			log.Error("Pickup date is required for order", zap.String("order_id", order.ID))
			return &utils.ValidationError{Message: "Pickup date is required for order"}
		}

		if order.DeliveryDate == "" {
			log.Error("Delivery date is required for order", zap.String("order_id", order.ID))
			return &utils.ValidationError{Message: "Delivery date is required for order"}
		}

		if order.PickupDate > order.DeliveryDate {
			log.Error("Pickup date must be before delivery date", zap.String("order_id", order.ID))
			return &utils.ValidationError{Message: "Pickup date must be before delivery date"}
		}

	}

	return nil
}
