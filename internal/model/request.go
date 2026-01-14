package model

type Request struct {
	Truck  Truck   `json:"truck"`
	Orders []Order `json:"orders"`
}

type Truck struct {
	ID            string `json:"id"`
	MaxWeightLbs  int64  `json:"max_weight_lbs"`
	MaxVolumeCuft int64  `json:"max_volume_cuft"`
}

type Order struct {
	ID           string `json:"id"`
	WeightLbs    int64  `json:"weight_lbs"`
	VolumeCuft   int64  `json:"volume_cuft"`
	PayoutCents  int64  `json:"payout_cents"`
	Origin       string `json:"origin"`
	Destination  string `json:"destination"`
	PickupDate   string `json:"pickup_date"`
	DeliveryDate string `json:"delivery_date"`
	IsHazmat     bool   `json:"is_hazmat"`
}
