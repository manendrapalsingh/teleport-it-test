package model

import "time"

type PreOptimizedOrder struct {
	Payout      int64
	Weight      int64
	Volume      int64
	Pickup      time.Time
	Delivery    time.Time
	Origin      string
	Destination string
	IsHazmat    bool
	ID          string
}
