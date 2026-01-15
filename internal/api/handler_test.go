package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"teleport-it/internal/model"
	"teleport-it/internal/services/cache"
	"teleport-it/internal/utils"
)

func TestOptimizerHandler(t *testing.T) {
	logger := zap.NewNop()
	maxPayloadSize := int64(10 * 1024 * 1024) // 10MB

	// Initialize cache
	err := cache.Init(logger)
	require.NoError(t, err)

	t.Run("valid POST request", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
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
			},
		}

		body, err := json.Marshal(request)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/load-optimizer/optimize", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		OptimizerHandler(w, req, logger, maxPayloadSize)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

		var response model.Response
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "truck-123", response.TruckID)
	})

	t.Run("GET request should return 405", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/load-optimizer/optimize", nil)
		w := httptest.NewRecorder()

		OptimizerHandler(w, req, logger, maxPayloadSize)

		assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
		assert.Contains(t, w.Body.String(), "Method not allowed")
	})

	t.Run("invalid JSON body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/load-optimizer/optimize", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		OptimizerHandler(w, req, logger, maxPayloadSize)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Invalid request body")
	})

	t.Run("payload too large", func(t *testing.T) {
		largePayload := make([]byte, maxPayloadSize+1)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/load-optimizer/optimize", bytes.NewReader(largePayload))
		req.ContentLength = maxPayloadSize + 1
		w := httptest.NewRecorder()

		OptimizerHandler(w, req, logger, maxPayloadSize)

		assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
		assert.Contains(t, w.Body.String(), "Payload too large")
	})

	t.Run("valid request with empty orders", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{},
		}

		body, err := json.Marshal(request)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/load-optimizer/optimize", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		OptimizerHandler(w, req, logger, maxPayloadSize)

		assert.Equal(t, http.StatusOK, w.Code)

		var response model.Response
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "truck-123", response.TruckID)
		assert.Empty(t, response.SelectedOrdersIDs)
	})

	t.Run("valid request with multiple orders", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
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
			},
		}

		body, err := json.Marshal(request)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/load-optimizer/optimize", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		OptimizerHandler(w, req, logger, maxPayloadSize)

		assert.Equal(t, http.StatusOK, w.Code)

		var response model.Response
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "truck-123", response.TruckID)
		assert.GreaterOrEqual(t, len(response.SelectedOrdersIDs), 0)
	})
}

func TestValidateRequest(t *testing.T) {
	logger := zap.NewNop()

	t.Run("missing truck ID", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Truck ID is required")
	})

	t.Run("invalid max weight - zero", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  0,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Max weight is required")
	})

	t.Run("invalid max weight - negative", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  -100,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Max weight is required")
	})

	t.Run("invalid max volume - zero", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 0,
			},
			Orders: []model.Order{},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Max volume is required")
	})

	t.Run("invalid max volume - negative", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: -100,
			},
			Orders: []model.Order{},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Max volume is required")
	})

	t.Run("empty orders should be valid", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{},
		}

		err := validateRequest(request, logger)
		assert.NoError(t, err)
	})

	t.Run("missing order ID", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "",
					PayoutCents:  250000,
					WeightLbs:    18000,
					VolumeCuft:   1200,
					Origin:       "Los Angeles, CA",
					Destination:  "Dallas, TX",
					PickupDate:   "2025-12-05",
					DeliveryDate: "2025-12-09",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Order ID is required")
	})

	t.Run("invalid order weight - zero", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "ord-001",
					PayoutCents:  250000,
					WeightLbs:    0,
					VolumeCuft:   1200,
					Origin:       "Los Angeles, CA",
					Destination:  "Dallas, TX",
					PickupDate:   "2025-12-05",
					DeliveryDate: "2025-12-09",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Weight is required")
	})

	t.Run("invalid order volume - zero", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "ord-001",
					PayoutCents:  250000,
					WeightLbs:    18000,
					VolumeCuft:   0,
					Origin:       "Los Angeles, CA",
					Destination:  "Dallas, TX",
					PickupDate:   "2025-12-05",
					DeliveryDate: "2025-12-09",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Volume is required")
	})

	t.Run("invalid order payout - zero", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "ord-001",
					PayoutCents:  0,
					WeightLbs:    18000,
					VolumeCuft:   1200,
					Origin:       "Los Angeles, CA",
					Destination:  "Dallas, TX",
					PickupDate:   "2025-12-05",
					DeliveryDate: "2025-12-09",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Payout is required")
	})

	t.Run("missing origin", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "ord-001",
					PayoutCents:  250000,
					WeightLbs:    18000,
					VolumeCuft:   1200,
					Origin:       "",
					Destination:  "Dallas, TX",
					PickupDate:   "2025-12-05",
					DeliveryDate: "2025-12-09",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Origin is required")
	})

	t.Run("missing destination", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "ord-001",
					PayoutCents:  250000,
					WeightLbs:    18000,
					VolumeCuft:   1200,
					Origin:       "Los Angeles, CA",
					Destination:  "",
					PickupDate:   "2025-12-05",
					DeliveryDate: "2025-12-09",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Destination is required")
	})

	t.Run("missing pickup date", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "ord-001",
					PayoutCents:  250000,
					WeightLbs:    18000,
					VolumeCuft:   1200,
					Origin:       "Los Angeles, CA",
					Destination:  "Dallas, TX",
					PickupDate:   "",
					DeliveryDate: "2025-12-09",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Pickup date is required")
	})

	t.Run("missing delivery date", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "ord-001",
					PayoutCents:  250000,
					WeightLbs:    18000,
					VolumeCuft:   1200,
					Origin:       "Los Angeles, CA",
					Destination:  "Dallas, TX",
					PickupDate:   "2025-12-05",
					DeliveryDate: "",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Delivery date is required")
	})

	t.Run("pickup date after delivery date", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
				{
					ID:           "ord-001",
					PayoutCents:  250000,
					WeightLbs:    18000,
					VolumeCuft:   1200,
					Origin:       "Los Angeles, CA",
					Destination:  "Dallas, TX",
					PickupDate:   "2025-12-10",
					DeliveryDate: "2025-12-09",
					IsHazmat:     false,
				},
			},
		}

		err := validateRequest(request, logger)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Pickup date must be before delivery date")
	})

	t.Run("valid request", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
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
			},
		}

		err := validateRequest(request, logger)
		assert.NoError(t, err)
	})

	t.Run("multiple orders validation", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-123",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{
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
			},
		}

		err := validateRequest(request, logger)
		assert.NoError(t, err)
	})
}

func TestValidationError(t *testing.T) {
	t.Run("validation error implements error interface", func(t *testing.T) {
		err := &utils.ValidationError{Message: "Test error"}
		assert.Error(t, err)
		assert.Equal(t, "Test error", err.Error())
	})
}
