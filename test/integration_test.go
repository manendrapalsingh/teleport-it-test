//go:build integration
// +build integration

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
