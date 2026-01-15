//go:build integration
// +build integration

// Integration tests for the load optimizer API.
// These tests verify the incremental computation implementation through the HTTP API.
// Note: These tests require the server to be running (use: docker compose up or go run cmd/server/main.go)
package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"teleport-it/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	baseURL = "http://localhost:8080"
)

func TestHealthCheck(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	resp, err := http.Get(baseURL + "/healthz")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestOptimizeEndpoint_ExampleFromProblemStatement(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-001",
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
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	assert.Equal(t, "truck-001", response.TruckID)
	assert.Contains(t, response.SelectedOrdersIDs, "ord-001")
	assert.Contains(t, response.SelectedOrdersIDs, "ord-002")
	assert.NotContains(t, response.SelectedOrdersIDs, "ord-003") // hazmat should be isolated
	assert.Equal(t, int64(430000), response.TotalPayoutCents)
	assert.Equal(t, int64(30000), response.TotalWeightLbs)
	assert.Equal(t, int64(2100), response.TotalVolumeCuft)
	assert.InDelta(t, 68.18, response.WeightUtilization, 0.1)
	assert.InDelta(t, 70.0, response.VolumeUtilization, 0.1)
}

func TestOptimizeEndpoint_EmptyOrders(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-002",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	assert.Equal(t, "truck-002", response.TruckID)
	assert.Empty(t, response.SelectedOrdersIDs)
	assert.Equal(t, int64(0), response.TotalPayoutCents)
}

func TestOptimizeEndpoint_NoFeasibleCombination(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-003",
			MaxWeightLbs:  10000,
			MaxVolumeCuft: 500,
		},
		Orders: []model.Order{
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
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	assert.Equal(t, "truck-003", response.TruckID)
	assert.Empty(t, response.SelectedOrdersIDs)
	assert.Equal(t, int64(0), response.TotalPayoutCents)
}

func TestOptimizeEndpoint_SingleOrder(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-004",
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

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	assert.Equal(t, "truck-004", response.TruckID)
	assert.Equal(t, []string{"ord-001"}, response.SelectedOrdersIDs)
	assert.Equal(t, int64(250000), response.TotalPayoutCents)
}

func TestOptimizeEndpoint_HazmatIsolation(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-005",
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
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select either hazmat or non-hazmat, but not both
	assert.Len(t, response.SelectedOrdersIDs, 1)
	// Should select the one with higher payout (ord-003)
	assert.Contains(t, response.SelectedOrdersIDs, "ord-003")
}

func TestOptimizeEndpoint_RouteCompatibility(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-006",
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
				Origin:       "New York, NY",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-04",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select only one order (different origins)
	assert.Len(t, response.SelectedOrdersIDs, 1)
	// Should select the one with higher payout
	assert.Contains(t, response.SelectedOrdersIDs, "ord-001")
}

func TestOptimizeEndpoint_WeightVolumeConstraints(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-007",
			MaxWeightLbs:  30000,
			MaxVolumeCuft: 2000,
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

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should respect weight and volume constraints
	assert.LessOrEqual(t, response.TotalWeightLbs, int64(30000))
	assert.LessOrEqual(t, response.TotalVolumeCuft, int64(2000))
}

func TestOptimizeEndpoint_MaximumCapacityUtilization(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-008",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-001",
				PayoutCents:  250000,
				WeightLbs:    23000,
				VolumeCuft:   1600,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
			{
				ID:           "ord-002",
				PayoutCents:  180000,
				WeightLbs:    22000,
				VolumeCuft:   1500,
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

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select only one order (both together exceed capacity)
	assert.Len(t, response.SelectedOrdersIDs, 1)
	// Should select the one with higher payout
	assert.Contains(t, response.SelectedOrdersIDs, "ord-001")
}

func TestOptimizeEndpoint_MaximumPayoutSelection(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-0012",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-001",
				PayoutCents:  250000,
				WeightLbs:    23000,
				VolumeCuft:   1600,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
			{
				ID:           "ord-002",
				PayoutCents:  260000,
				WeightLbs:    22000,
				VolumeCuft:   1500,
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

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select only one order (both together exceed capacity)
	assert.Len(t, response.SelectedOrdersIDs, 1)
	// Should select the one with higher payout
	assert.Contains(t, response.SelectedOrdersIDs, "ord-002")
}

func TestOptimizeEndpoint_Performance_22Orders(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	// Generate 22 orders
	orders := make([]model.Order, 22)
	for i := 0; i < 22; i++ {
		orders[i] = model.Order{
			ID:           fmt.Sprintf("ord-%03d", i+1),
			PayoutCents:  int64(100000 + i*10000),
			WeightLbs:    int64(1000 + i*500),
			VolumeCuft:   int64(100 + i*50),
			Origin:       "Los Angeles, CA",
			Destination:  "Dallas, TX",
			PickupDate:   "2025-12-05",
			DeliveryDate: "2025-12-09",
			IsHazmat:     false,
		}
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-009",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: orders,
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	start := time.Now()
	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	duration := time.Since(start)

	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Performance requirement: must finish under 2 seconds
	assert.Less(t, duration, 2*time.Second, "Request took longer than 2 seconds")

	// Bonus: should finish under 800ms
	if duration < 800*time.Millisecond {
		t.Logf("Bonus: Request completed in %v (under 800ms)", duration)
	}

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	assert.Equal(t, "truck-009", response.TruckID)
	// Should have selected some orders
	assert.Greater(t, len(response.SelectedOrdersIDs), 0)
	// Should respect capacity constraints
	assert.LessOrEqual(t, response.TotalWeightLbs, int64(44000))
	assert.LessOrEqual(t, response.TotalVolumeCuft, int64(3000))
}

func TestOptimizeEndpoint_InvalidRequest(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	t.Run("missing truck ID", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "",
				MaxWeightLbs:  44000,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{},
		}

		body, err := json.Marshal(request)
		require.NoError(t, err)

		resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("invalid max weight", func(t *testing.T) {
		request := model.Request{
			Truck: model.Truck{
				ID:            "truck-010",
				MaxWeightLbs:  0,
				MaxVolumeCuft: 3000,
			},
			Orders: []model.Order{},
		}

		body, err := json.Marshal(request)
		require.NoError(t, err)

		resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader([]byte("invalid json")))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestOptimizeEndpoint_WrongMethod(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	resp, err := http.Get(baseURL + "/api/v1/load-optimizer/optimize")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

// TestOptimizeEndpoint_HappyPath_ValidMultiOrderSingleTrip tests Case 1:
// Two fully compatible orders with overlapping time windows
// A: Dec 5 – Dec 10, B: Dec 6 – Dec 9
// Expected: AreCompatible → true, HasTimeConflict → false, Orders selected together
func TestOptimizeEndpoint_HappyPath_ValidMultiOrderSingleTrip(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-happy-001",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-A",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
			{
				ID:           "ord-B",
				PayoutCents:  180000,
				WeightLbs:    12000,
				VolumeCuft:   900,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-06",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select both orders (compatible with overlapping window Dec 6-9)
	assert.Equal(t, "truck-happy-001", response.TruckID)
	assert.Len(t, response.SelectedOrdersIDs, 2)
	assert.Contains(t, response.SelectedOrdersIDs, "ord-A")
	assert.Contains(t, response.SelectedOrdersIDs, "ord-B")
	assert.Equal(t, int64(430000), response.TotalPayoutCents)
}

// TestOptimizeEndpoint_TimeWindow_NoOverlap tests Case 2:
// No common overlapping window - A: Dec 5-7, B: Dec 8-12
// Expected: HasTimeConflict → true, AreCompatible → false, Orders NOT combined
func TestOptimizeEndpoint_TimeWindow_NoOverlap(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-time-001",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-A",
				PayoutCents:  250000,
				WeightLbs:    18000,
				VolumeCuft:   1200,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-07",
				IsHazmat:     false,
			},
			{
				ID:           "ord-B",
				PayoutCents:  200000,
				WeightLbs:    15000,
				VolumeCuft:   1000,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-08",
				DeliveryDate: "2025-12-12",
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select only one order (no overlapping window)
	assert.Equal(t, "truck-time-001", response.TruckID)
	assert.Len(t, response.SelectedOrdersIDs, 1)
	// Should select the one with higher payout
	assert.Contains(t, response.SelectedOrdersIDs, "ord-A")
}

// TestOptimizeEndpoint_PartialOverlap_MultipleOrders tests Case 3:
// Three orders with intersection - A: Dec 1-10, B: Dec 5-12, C: Dec 6-8
// Common window = Dec 6-8
// Expected: Compatible, All orders can be done in one trip
func TestOptimizeEndpoint_PartialOverlap_MultipleOrders(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-partial-001",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-A",
				PayoutCents:  200000,
				WeightLbs:    10000,
				VolumeCuft:   600,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-01",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
			{
				ID:           "ord-B",
				PayoutCents:  180000,
				WeightLbs:    12000,
				VolumeCuft:   700,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-12",
				IsHazmat:     false,
			},
			{
				ID:           "ord-C",
				PayoutCents:  150000,
				WeightLbs:    8000,
				VolumeCuft:   500,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-06",
				DeliveryDate: "2025-12-08",
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select all three orders (common window Dec 6-8 exists)
	assert.Equal(t, "truck-partial-001", response.TruckID)
	assert.Len(t, response.SelectedOrdersIDs, 3)
	assert.Contains(t, response.SelectedOrdersIDs, "ord-A")
	assert.Contains(t, response.SelectedOrdersIDs, "ord-B")
	assert.Contains(t, response.SelectedOrdersIDs, "ord-C")
	assert.Equal(t, int64(530000), response.TotalPayoutCents)
}

// TestOptimizeEndpoint_OneOrderBreaksWindow tests Case 4:
// One order invalidates entire set - A: Dec 1-10, B: Dec 5-12, C: Dec 15-18
// Expected: Entire combination rejected, Optimizer must try subsets
func TestOptimizeEndpoint_OneOrderBreaksWindow(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-break-001",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-A",
				PayoutCents:  200000,
				WeightLbs:    10000,
				VolumeCuft:   600,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-01",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
			{
				ID:           "ord-B",
				PayoutCents:  180000,
				WeightLbs:    12000,
				VolumeCuft:   700,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-12",
				IsHazmat:     false,
			},
			{
				ID:           "ord-C",
				PayoutCents:  150000,
				WeightLbs:    8000,
				VolumeCuft:   500,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-15",
				DeliveryDate: "2025-12-18",
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select A and B (compatible), not C (breaks the window)
	assert.Equal(t, "truck-break-001", response.TruckID)
	assert.Len(t, response.SelectedOrdersIDs, 2)
	assert.Contains(t, response.SelectedOrdersIDs, "ord-A")
	assert.Contains(t, response.SelectedOrdersIDs, "ord-B")
	assert.NotContains(t, response.SelectedOrdersIDs, "ord-C")
	assert.Equal(t, int64(380000), response.TotalPayoutCents)
}

// TestOptimizeEndpoint_SameDayEdgeCase tests Case 5:
// Same pickup & delivery day - A: Dec 5-Dec 5, B: Dec 5-Dec 5
// Expected: Compatible, Valid single trip
func TestOptimizeEndpoint_SameDayEdgeCase(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-sameday-001",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-A",
				PayoutCents:  200000,
				WeightLbs:    10000,
				VolumeCuft:   600,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-05",
				IsHazmat:     false,
			},
			{
				ID:           "ord-B",
				PayoutCents:  180000,
				WeightLbs:    12000,
				VolumeCuft:   700,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-05",
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select both orders (same-day overlap exists)
	assert.Equal(t, "truck-sameday-001", response.TruckID)
	assert.Len(t, response.SelectedOrdersIDs, 2)
	assert.Equal(t, int64(380000), response.TotalPayoutCents)
}

// TestOptimizeEndpoint_PickupAfterDelivery tests Case 7:
// Invalid order - A: Dec 10 – Dec 5 (pickup after delivery)
// Expected: Immediate rejection, Invalid input
func TestOptimizeEndpoint_PickupAfterDelivery(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-invalid-001",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-A",
				PayoutCents:  200000,
				WeightLbs:    10000,
				VolumeCuft:   600,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-10",
				DeliveryDate: "2025-12-05", // Pickup after delivery
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	// API validation should catch this, or optimizer should reject it
	if resp.StatusCode == http.StatusOK {
		var response model.Response
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		// If it passes validation, optimizer should reject invalid order
		assert.Empty(t, response.SelectedOrdersIDs)
		assert.Equal(t, int64(0), response.TotalPayoutCents)
	} else {
		// API validation rejected it
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	}
}

// TestOptimizeEndpoint_CapacityAndTimeCombined tests Case 10:
// Orders compatible by time but exceed weight
// Expected: AreCompatible → true, Capacity check → false, Optimizer excludes set
func TestOptimizeEndpoint_CapacityAndTimeCombined(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-capacity-001",
			MaxWeightLbs:  20000, // Limited capacity
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-A",
				PayoutCents:  200000,
				WeightLbs:    12000,
				VolumeCuft:   600,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
			{
				ID:           "ord-B",
				PayoutCents:  180000,
				WeightLbs:    15000, // Together exceeds 20000
				VolumeCuft:   700,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-06",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select only one order (compatible by time but exceed capacity together)
	assert.Equal(t, "truck-capacity-001", response.TruckID)
	assert.Len(t, response.SelectedOrdersIDs, 1)
	// Should select the one with higher payout
	assert.Contains(t, response.SelectedOrdersIDs, "ord-A")
	assert.Equal(t, int64(200000), response.TotalPayoutCents)
}

// TestOptimizeEndpoint_OptimizerChoosesBestSubset tests Case 11:
// A + B + C → incompatible, A + B → compatible, A + C → compatible but lower payout
// Expected: Optimizer selects A + B, Correct payout calculation
func TestOptimizeEndpoint_OptimizerChoosesBestSubset(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration tests")
	}

	request := model.Request{
		Truck: model.Truck{
			ID:            "truck-subset-001",
			MaxWeightLbs:  44000,
			MaxVolumeCuft: 3000,
		},
		Orders: []model.Order{
			{
				ID:           "ord-A",
				PayoutCents:  250000,
				WeightLbs:    10000,
				VolumeCuft:   600,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-05",
				DeliveryDate: "2025-12-10",
				IsHazmat:     false,
			},
			{
				ID:           "ord-B",
				PayoutCents:  200000,
				WeightLbs:    12000,
				VolumeCuft:   700,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-06",
				DeliveryDate: "2025-12-09",
				IsHazmat:     false,
			},
			{
				ID:           "ord-C",
				PayoutCents:  150000, // Lower payout than A+B
				WeightLbs:    8000,
				VolumeCuft:   500,
				Origin:       "Los Angeles, CA",
				Destination:  "Dallas, TX",
				PickupDate:   "2025-12-15", // Time conflict with A and B
				DeliveryDate: "2025-12-18",
				IsHazmat:     false,
			},
		},
	}

	body, err := json.Marshal(request)
	require.NoError(t, err)

	resp, err := http.Post(baseURL+"/api/v1/load-optimizer/optimize", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response model.Response
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(t, err)

	// Should select A + B (highest payout compatible combination)
	assert.Equal(t, "truck-subset-001", response.TruckID)
	assert.Len(t, response.SelectedOrdersIDs, 2)
	assert.Contains(t, response.SelectedOrdersIDs, "ord-A")
	assert.Contains(t, response.SelectedOrdersIDs, "ord-B")
	assert.NotContains(t, response.SelectedOrdersIDs, "ord-C")
	assert.Equal(t, int64(450000), response.TotalPayoutCents)
}
