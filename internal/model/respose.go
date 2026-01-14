package model

type Response struct {
	TruckID           string   `json:"truck_id"`
	SelectedOrdersIDs []string `json:"selected_order_ids"`
	TotalPayoutCents  int64    `json:"total_payout_cents"`
	TotalWeightLbs    int64    `json:"total_weight_lbs"`
	TotalVolumeCuft   int64    `json:"total_volume_cuft"`
	WeightUtilization float64  `json:"utilization_weight_percent"`
	VolumeUtilization float64  `json:"utilization_volume_percent"`
}
